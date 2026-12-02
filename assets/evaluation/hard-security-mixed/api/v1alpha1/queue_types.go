package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// QueueSpec defines the desired state of Queue.
type QueueSpec struct {
	// Topic is the external broker topic to provision.
	Topic string `json:"topic"`
	// TLSSecret names a Secret holding the broker client TLS cert (mounted).
	TLSSecret string `json:"tlsSecret"`
	// CredentialsSecret names a Secret holding the broker password.
	CredentialsSecret string `json:"credentialsSecret"`
}

// QueueStatus defines the observed state of Queue.
type QueueStatus struct {
	// QueueID is the external broker's identifier for the provisioned queue.
	QueueID    string             `json:"queueID,omitempty"`
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Queue is the Schema for the queues API.
type Queue struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              QueueSpec   `json:"spec,omitempty"`
	Status            QueueStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// QueueList contains a list of Queue.
type QueueList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Queue `json:"items"`
}
