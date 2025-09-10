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

// ReconcilerSpec defines the desired state of Reconciler.
type ReconcilerSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Replicas holds the number of replicas for the deployment. Default 1.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	Replicas int32 `json:"replicas,omitempty"`

	// Namespace holds the namespace for the deployment. Default "reconciler".
	// +optional
	// +kubebuilder:default="reconciler"
	Namespace string `json:"namespace,omitempty"`

	// Name holds the name for the deployment. Default "reconciler".
	// +optional
	// +kubebuilder:default="reconciler"
	Name string `json:"name,omitempty"`
}

// ReconcilerStatus defines the observed state of Reconciler.
type ReconcilerStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Conditions store the status conditions of the Reconciler instances
	// +optional
	// +operator-sdk:csv:customresourcedefinitions:type=status
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type" protobuf:"bytes,1,rep,name=conditions"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,shortName=re
// +kubebuilder:printcolumn:name="Replicas",type="integer",JSONPath=`.spec.replicas`

// Reconciler is the Schema for the reconcilers API.
type Reconciler struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:Required
	Spec   ReconcilerSpec   `json:"spec"`
	Status ReconcilerStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ReconcilerList contains a list of Reconciler.
type ReconcilerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Reconciler `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Reconciler{}, &ReconcilerList{})
}
