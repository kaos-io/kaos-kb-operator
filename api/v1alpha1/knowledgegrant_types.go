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

// GrantSlice is the bounded portion of knowledge a grant exposes (PRD D-08).
type GrantSlice struct {
	// +optional
	Classes []string `json:"classes,omitempty"`
	// +optional
	Domains []string `json:"domains,omitempty"`
}

// KnowledgeGrantSpec is a bounded, revocable share from the owning tenant to a consumer
// tenant of the same organisation (PRD D-08, §8.4). Deleting the grant revokes on every
// surface (AC-16); a past-expiry grant is inert.
type KnowledgeGrantSpec struct {
	// consumer is the tenant receiving the slice (same KubeOrg only in v1).
	// +required
	Consumer string `json:"consumer"`
	// slice is what is shared; empty classes+domains shares nothing.
	// +optional
	Slice GrantSlice `json:"slice,omitempty"`
	// expires is an optional RFC3339 expiry.
	// +optional
	Expires string `json:"expires,omitempty"`
}

// KnowledgeGrantStatus defines the observed state of KnowledgeGrant.
type KnowledgeGrantStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the KnowledgeGrant resource.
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

	// active is true while the grant is in effect (set false past expiry or on revoke).
	// +optional
	Active bool `json:"active,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// KnowledgeGrant is the Schema for the knowledgegrants API
type KnowledgeGrant struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of KnowledgeGrant
	// +required
	Spec KnowledgeGrantSpec `json:"spec"`

	// status defines the observed state of KnowledgeGrant
	// +optional
	Status KnowledgeGrantStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// KnowledgeGrantList contains a list of KnowledgeGrant
type KnowledgeGrantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []KnowledgeGrant `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &KnowledgeGrant{}, &KnowledgeGrantList{})
		return nil
	})
}
