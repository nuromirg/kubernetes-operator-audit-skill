package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BucketSpec defines the desired external object-storage bucket.
type BucketSpec struct {
	// Region is the cloud region the bucket is provisioned in.
	Region string `json:"region"`
}

// BucketStatus records the provisioned external identity.
type BucketStatus struct {
	// BucketID is the external provider's identifier for the bucket.
	BucketID string `json:"bucketID,omitempty"`
	Phase    string `json:"phase,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type Bucket struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BucketSpec   `json:"spec,omitempty"`
	Status BucketStatus `json:"status,omitempty"`
}
