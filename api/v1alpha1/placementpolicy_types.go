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

// Distribution represents the capacity type percentage split.
type Distribution struct {
	// Spot percentage split (0-100)
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	// +required
	Spot int32 `json:"spot"`

	// OnDemand percentage split (0-100)
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	// +required
	OnDemand int32 `json:"onDemand"`
}

// PlacementPolicySpec defines the desired state of PlacementPolicy
type PlacementPolicySpec struct {
	// Selector matches the pods that this policy applies to
	// +required
	Selector metav1.LabelSelector `json:"selector"`

	// Distribution represents the desired percentage distribution of capacity types
	// +required
	Distribution Distribution `json:"distribution"`
}

// PlacementPolicyStatus defines the observed state of PlacementPolicy.
type PlacementPolicyStatus struct {
	// ActivePods tracks the total number of pods observed matching this policy.
	// +optional
	ActivePods int32 `json:"activePods,omitempty"`

	// conditions represent the current state of the PlacementPolicy resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=pp

// PlacementPolicy is the Schema for the placementpolicies API
type PlacementPolicy struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of PlacementPolicy
	// +required
	Spec PlacementPolicySpec `json:"spec"`

	// status defines the observed state of PlacementPolicy
	// +optional
	Status PlacementPolicyStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// PlacementPolicyList contains a list of PlacementPolicy
type PlacementPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []PlacementPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &PlacementPolicy{}, &PlacementPolicyList{})
		return nil
	})
}
