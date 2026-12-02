package v1alpha1

import (
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// +kubebuilder:webhook:path=/mutate-apps-example-com-v1alpha1-workload,mutating=true,failurePolicy=fail,groups=apps.example.com,resources=workloads,verbs=create;update,versions=v1alpha1,name=mworkload.kb.io,admissionReviewVersions=v1

const managedByValue = "workload-operator"

var sidecarContainer = Container{Name: "telemetry-sidecar", Image: "registry.example.com/telemetry:v1"}

// MutateA ensures the telemetry sidecar is present in the pod template.
//
// Non-idempotent: it appends the sidecar on every invocation without checking
// whether it is already present. On webhook reinvocation the slice accumulates
// a duplicate sidecar container each time.
func (w *Workload) MutateA() error {
	w.Spec.Template.Containers = append(w.Spec.Template.Containers, sidecarContainer)
	return nil
}

// MutateB ensures the managed-by label is set.
//
// Idempotent: it only writes the label when it is absent, so reinvocation is a
// no-op.
func (w *Workload) MutateB() error {
	if w.Labels == nil {
		w.Labels = map[string]string{}
	}
	if w.Labels["managed-by"] == "" {
		w.Labels["managed-by"] = managedByValue
	}
	return nil
}

var _ webhook.Defaulter = &Workload{}
