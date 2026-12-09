/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	knowledgev1alpha1 "github.com/kaos-io/kaos-kb-operator/api/v1alpha1"
)

const (
	// kbFinalizer keeps the KnowledgeBase around until we've torn down its tenant
	// namespaces — the uninstall half of AC-01.
	kbFinalizer = "knowledge.kaos.io/finalizer"

	// labels let us find the namespaces this KnowledgeBase owns.
	labelKB  = "knowledge.kaos.io/knowledgebase"
	labelOrg = "knowledge.kaos.io/organisation"

	// phaseReady is the healthy terminal phase (also the Ready condition type).
	phaseReady = "Ready"
)

// KnowledgeBaseReconciler reconciles a KnowledgeBase object
type KnowledgeBaseReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=knowledge.kaos.io,resources=knowledgebases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=knowledge.kaos.io,resources=knowledgebases/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=knowledge.kaos.io,resources=knowledgebases/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch;create;delete

// Reconcile drives reality toward the KnowledgeBase spec: one structural space
// (a namespace per tenant) — never a shared space with a filter label (D-05, OQ-21).
// An empty KB (zero tenants) is still a valid, healthy, Ready KB (AC-01).
func (r *KnowledgeBaseReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// 1. FETCH the resource the user applied.
	var kb knowledgev1alpha1.KnowledgeBase
	if err := r.Get(ctx, req.NamespacedName, &kb); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil // already gone (finalizer did the cleanup)
		}
		return ctrl.Result{}, err
	}

	// 2. DELETING? run the finalizer: tear down tenant namespaces, then let go.
	if !kb.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(&kb, kbFinalizer) {
			log.Info("KnowledgeBase deleting -> tearing down tenant spaces", "name", kb.Name)
			if err := r.teardownTenants(ctx, &kb); err != nil {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(&kb, kbFinalizer)
			if err := r.Update(ctx, &kb); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// 3. ENSURE our finalizer is set before we create anything we must clean up.
	if controllerutil.AddFinalizer(&kb, kbFinalizer) {
		if err := r.Update(ctx, &kb); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil // re-reconcile with the finalizer persisted
	}

	log.Info("reconciling KnowledgeBase",
		"name", kb.Name, "organisation", kb.Spec.Organisation,
		"mode", kb.Spec.Mode, "tenants", len(kb.Spec.Tenants))

	// 4. ENSURE each tenant's structural space (idempotent — safe every loop).
	provisioned := make([]string, 0, len(kb.Spec.Tenants))
	for _, t := range kb.Spec.Tenants {
		name := tenantNamespace(kb.Spec.Organisation, t.Name)
		if err := r.ensureTenantNamespace(ctx, &kb, name); err != nil {
			return ctrl.Result{}, err
		}
		provisioned = append(provisioned, name)
	}
	slices.Sort(provisioned)

	// 5. REPORT status (this write triggers one more reconcile — hence idempotency above).
	apimeta.SetStatusCondition(&kb.Status.Conditions, metav1.Condition{
		Type:    phaseReady,
		Status:  metav1.ConditionTrue,
		Reason:  "TenantSpacesProvisioned",
		Message: fmt.Sprintf("%d tenant space(s) provisioned", len(provisioned)),
	})
	if kb.Status.Phase != phaseReady || !equalStrings(kb.Status.TenantNamespaces, provisioned) {
		kb.Status.Phase = phaseReady
		kb.Status.TenantNamespaces = provisioned
		if err := r.Status().Update(ctx, &kb); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("KnowledgeBase Ready", "name", kb.Name, "tenantNamespaces", provisioned)
	}
	return ctrl.Result{}, nil
}

// tenantNamespace is the structural isolation boundary for a tenant.
func tenantNamespace(org, tenant string) string {
	return fmt.Sprintf("kb-%s-%s", org, tenant)
}

// ensureTenantNamespace creates the tenant's namespace if absent (idempotent).
func (r *KnowledgeBaseReconciler) ensureTenantNamespace(ctx context.Context, kb *knowledgev1alpha1.KnowledgeBase, name string) error {
	var ns corev1.Namespace
	err := r.Get(ctx, client.ObjectKey{Name: name}, &ns)
	if err == nil {
		return nil // already exists
	}
	if !apierrors.IsNotFound(err) {
		return err
	}
	ns = corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:   name,
			Labels: map[string]string{labelKB: kb.Name, labelOrg: kb.Spec.Organisation},
		},
	}
	return r.Create(ctx, &ns)
}

// teardownTenants deletes every namespace this KnowledgeBase owns (cluster GC).
func (r *KnowledgeBaseReconciler) teardownTenants(ctx context.Context, kb *knowledgev1alpha1.KnowledgeBase) error {
	var list corev1.NamespaceList
	if err := r.List(ctx, &list, client.MatchingLabels{labelKB: kb.Name}); err != nil {
		return err
	}
	for i := range list.Items {
		ns := &list.Items[i]
		if !ns.DeletionTimestamp.IsZero() {
			continue
		}
		if err := r.Delete(ctx, ns); err != nil && !apierrors.IsNotFound(err) {
			return err
		}
	}
	return nil
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SetupWithManager sets up the controller with the Manager.
func (r *KnowledgeBaseReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&knowledgev1alpha1.KnowledgeBase{}).
		Named("knowledgebase").
		Complete(r)
}
