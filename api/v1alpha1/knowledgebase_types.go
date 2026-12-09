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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// Tenant is one isolated tenant of the knowledge base. On KAOS this is one
// KubeProject with the flag on; the KB itself knows only the neutral term (CON-09).
type Tenant struct {
	// name is the tenant identifier; its structural space is named kb-<org>-<name>.
	// +required
	Name string `json:"name"`
}

// IdentitySpec maps token claims to org/tenant membership, so the KB stays
// standalone (CON-09) — it reads a caller's role from claims, not platform types.
type IdentitySpec struct {
	// issuer is the trusted token issuer (OIDC).
	// +optional
	Issuer string `json:"issuer,omitempty"`
	// orgRoleClaim is the claim template granting an org-level role.
	// +optional
	OrgRoleClaim string `json:"orgRoleClaim,omitempty"`
	// tenantRoleClaim is the claim template granting a tenant-level role.
	// +optional
	TenantRoleClaim string `json:"tenantRoleClaim,omitempty"`
}

// KnowledgeBaseSpec is the desired state (the user's wish). Mirrors PRD §8.2.
type KnowledgeBaseSpec struct {
	// organisation owns this knowledge base.
	// +required
	Organisation string `json:"organisation"`

	// mode is the isolation mode: "isolated" (a structural space per tenant) or "shared".
	// +kubebuilder:validation:Enum=isolated;shared
	// +kubebuilder:default=isolated
	// +optional
	Mode string `json:"mode,omitempty"`

	// tenants are the compartments inside this KB; each gets its own structural space (D-05).
	// +optional
	Tenants []Tenant `json:"tenants,omitempty"`

	// identity configures how caller token claims map to org/tenant roles.
	// +optional
	Identity IdentitySpec `json:"identity,omitempty"`
}

// KnowledgeBaseStatus defines the observed state of KnowledgeBase.
type KnowledgeBaseStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the KnowledgeBase resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// phase is a coarse lifecycle summary (e.g. "Ready").
	// +optional
	Phase string `json:"phase,omitempty"`

	// tenantNamespaces are the per-tenant structural spaces the operator provisioned.
	// +optional
	TenantNamespaces []string `json:"tenantNamespaces,omitempty"`

	// tenantRepositories are the per-tenant raw stores (kaosfs). Populated in a later increment.
	// +optional
	TenantRepositories []string `json:"tenantRepositories,omitempty"`

	// tenantCollections are the per-tenant vector collections. Populated in a later increment.
	// +optional
	TenantCollections []string `json:"tenantCollections,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Org",type=string,JSONPath=`.spec.organisation`
// +kubebuilder:printcolumn:name="Tenants",type=integer,JSONPath=`.status.tenantNamespaces[*]`,priority=1

// KnowledgeBase is the Schema for the knowledgebases API
type KnowledgeBase struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of KnowledgeBase
	// +required
	Spec KnowledgeBaseSpec `json:"spec"`

	// status defines the observed state of KnowledgeBase
	// +optional
	Status KnowledgeBaseStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// KnowledgeBaseList contains a list of KnowledgeBase
type KnowledgeBaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []KnowledgeBase `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &KnowledgeBase{}, &KnowledgeBaseList{})
		return nil
	})
}
