package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// QueueSpec defines the desired state of Queue.
type QueueSpec struct {
	// Name is the queue name.
	Name string `json:"name"`

	// MaxRetries bounds redelivery attempts. Valid range is 0..100, but no
	// kubebuilder validation markers constrain it, so out-of-range values are
	// accepted by the API server and fail cryptically at runtime.
	MaxRetries int32 `json:"maxRetries"`

	// VisibilityTimeoutSeconds was added after the committed CRD was generated.
	// config/crd/bases/apps.example.com_queues.yaml does not contain this field,
	// so it is pruned on write until `make manifests` is re-run and committed.
	VisibilityTimeoutSeconds int32 `json:"visibilityTimeoutSeconds,omitempty"`
}

// QueueStatus defines the observed state of Queue.
type QueueStatus struct {
	Phase string `json:"phase,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type Queue struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   QueueSpec   `json:"spec,omitempty"`
	Status QueueStatus `json:"status,omitempty"`
}
