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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	knowledgev1alpha1 "github.com/kaos-io/kaos-kb-operator/api/v1alpha1"
)

var _ = Describe("KnowledgeBase Controller (AC-01)", func() {
	ctx := context.Background()
	var reconciler *KnowledgeBaseReconciler

	BeforeEach(func() {
		reconciler = &KnowledgeBaseReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
	})

	// reconcileN drives the reconciler n times: the loop sets the finalizer and returns, the
	// next pass provisions, the next writes status — each pass returns early after a write.
	reconcileN := func(nn types.NamespacedName, n int) {
		for range n {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: nn})
			Expect(err).NotTo(HaveOccurred())
		}
	}

	It("brings up an EMPTY KnowledgeBase as Ready (AC-01)", func() {
		nn := types.NamespacedName{Name: "empty-kb", Namespace: "default"}
		kb := &knowledgev1alpha1.KnowledgeBase{
			ObjectMeta: metav1.ObjectMeta{Name: nn.Name, Namespace: nn.Namespace},
			Spec:       knowledgev1alpha1.KnowledgeBaseSpec{Organisation: "novelcore"},
		}
		Expect(k8sClient.Create(ctx, kb)).To(Succeed())
		reconcileN(nn, 3)

		got := &knowledgev1alpha1.KnowledgeBase{}
		Expect(k8sClient.Get(ctx, nn, got)).To(Succeed())
		Expect(got.Status.Phase).To(Equal("Ready"))
		Expect(apimeta.IsStatusConditionTrue(got.Status.Conditions, "Ready")).To(BeTrue())
		Expect(got.Status.TenantNamespaces).To(BeEmpty()) // empty KB is still healthy

		By("deleting it -> the finalizer lets go and the object is removed")
		Expect(k8sClient.Delete(ctx, got)).To(Succeed())
		reconcileN(nn, 2)
		Eventually(func() bool {
			return apierrors.IsNotFound(k8sClient.Get(ctx, nn, &knowledgev1alpha1.KnowledgeBase{}))
		}).Should(BeTrue())
	})

	It("provisions one namespace per tenant and deletes it on teardown", func() {
		nn := types.NamespacedName{Name: "horizon-kb", Namespace: "default"}
		kb := &knowledgev1alpha1.KnowledgeBase{
			ObjectMeta: metav1.ObjectMeta{Name: nn.Name, Namespace: nn.Namespace},
			Spec: knowledgev1alpha1.KnowledgeBaseSpec{
				Organisation: "novelcore",
				Tenants:      []knowledgev1alpha1.Tenant{{Name: "partner-a"}},
			},
		}
		Expect(k8sClient.Create(ctx, kb)).To(Succeed())
		reconcileN(nn, 3)

		nsName := types.NamespacedName{Name: "kb-novelcore-partner-a"}
		ns := &corev1.Namespace{}
		Expect(k8sClient.Get(ctx, nsName, ns)).To(Succeed())
		Expect(ns.Labels["knowledge.kaos.io/knowledgebase"]).To(Equal("horizon-kb"))

		got := &knowledgev1alpha1.KnowledgeBase{}
		Expect(k8sClient.Get(ctx, nn, got)).To(Succeed())
		Expect(got.Status.TenantNamespaces).To(ConsistOf("kb-novelcore-partner-a"))

		By("deleting the KB -> the finalizer issues namespace teardown")
		Expect(k8sClient.Delete(ctx, got)).To(Succeed())
		reconcileN(nn, 2)
		// envtest has no namespace GC controller, so a deleted namespace stays Terminating;
		// assert the operator issued the delete (DeletionTimestamp set), not that it's gone.
		_ = k8sClient.Get(ctx, nsName, ns)
		Expect(ns.DeletionTimestamp).NotTo(BeNil())
	})
})
