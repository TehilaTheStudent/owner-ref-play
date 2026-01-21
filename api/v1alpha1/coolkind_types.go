/*
Copyright 2025.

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
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// GeometricPattern defines the type of geometric growth pattern
// +kubebuilder:validation:Enum=linear;binary;fibonacci;fractal;spiral;manytomany
type GeometricPattern string

const (
	// LinearPattern creates a single child per node (default)
	LinearPattern GeometricPattern = "linear"
	// BinaryPattern creates 2 children per node (binary tree)
	BinaryPattern GeometricPattern = "binary"
	// FibonacciPattern creates children following fibonacci sequence
	FibonacciPattern GeometricPattern = "fibonacci"
	// FractalPattern creates children with configurable branching factor
	FractalPattern GeometricPattern = "fractal"
	// SpiralPattern creates children in a spiral arrangement
	SpiralPattern GeometricPattern = "spiral"
	// ManyToManyPattern creates a many-to-many ownership graph:
	// root -> 10 children, 10 grandparents, each child owned by all grandparents
	ManyToManyPattern GeometricPattern = "manytomany"
)

// CoolKindSpec defines the desired state of CoolKind
type CoolKindSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// foo is an example field of CoolKind. Edit coolkind_types.go to remove/update
	// +optional
	Foo *string `json:"foo,omitempty"`

	// Level tracks the depth in the tree structure
	Level int `json:"level"`

	// Pattern defines the geometric growth pattern
	// +kubebuilder:default=linear
	// +optional
	Pattern GeometricPattern `json:"pattern,omitempty"`

	// BranchingFactor defines how many children to create (used with fractal pattern)
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +kubebuilder:default=3
	// +optional
	BranchingFactor int `json:"branchingFactor,omitempty"`

	// Position defines the spatial coordinates in the geometric structure
	// +optional
	Position *Position `json:"position,omitempty"`

	// Angle defines the angular position in degrees (used in spiral and fractal patterns)
	// +optional
	Angle *string `json:"angle,omitempty"`
}

// Position defines 2D coordinates for geometric positioning
type Position struct {
	X string `json:"x"`
	Y string `json:"y"`
}

// CoolKindStatus defines the observed state of CoolKind.
type CoolKindStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the CoolKind resource.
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
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// CoolKind is the Schema for the coolkinds API
type CoolKind struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of CoolKind
	// +required
	Spec CoolKindSpec `json:"spec"`

	// status defines the observed state of CoolKind
	// +optional
	Status CoolKindStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// CoolKindList contains a list of CoolKind
type CoolKindList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CoolKind `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CoolKind{}, &CoolKindList{})
}
