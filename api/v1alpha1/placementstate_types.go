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

// PlacementStateSpec defines the desired state of PlacementState
type PlacementStateSpec struct {
	// PolicyName binds this state to its corresponding PlacementPolicy
	// +required
	PolicyName string `json:"policyName"`
}

// PlacementStateStatus defines the observed state of PlacementState.
type PlacementStateStatus struct {
	// Total count of managed pods
	// +optional
	Total int32 `json:"total,omitempty"`

	// Spot count of managed pods on Spot capacity
	// +optional
	Spot int32 `json:"spot,omitempty"`

	// OnDemand count of managed pods on On-Demand capacity
	// +optional
	OnDemand int32 `json:"onDemand,omitempty"`

	// NextAssignment tells the webhook what capacity type to assign next
	// +kubebuilder:validation:Enum=spot;on-demand
	// +optional
	NextAssignment string `json:"nextAssignment,omitempty"`

	// conditions represent the current state of the PlacementState resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=ps

// PlacementState is the Schema for the placementstates API
type PlacementState struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of PlacementState
	// +required
	Spec PlacementStateSpec `json:"spec"`

	// status defines the observed state of PlacementState
	// +optional
	Status PlacementStateStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// PlacementStateList contains a list of PlacementState
type PlacementStateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []PlacementState `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &PlacementState{}, &PlacementStateList{})
		return nil
	})
}
