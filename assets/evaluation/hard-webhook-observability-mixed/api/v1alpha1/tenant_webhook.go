package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// +kubebuilder:webhook:path=/mutate-cache-example-com-v1alpha1-tenant,mutating=true,failurePolicy=fail,groups=cache.example.com,resources=tenants,verbs=create;update,versions=v1alpha1,name=mtenant.kb.io

var tenantlog = logf.Log.WithName("tenant-webhook")

func (r *Tenant) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).For(r).Complete()
}

var _ webhook.Defaulter = &Tenant{}

// Default applies defaulting mutations on the Tenant.
func (r *Tenant) Default() {
	tenantlog.Info("default", "name", r.Name)

	// Record the chain of controllers that have touched this object.
	// NOTE: Kubernetes may reinvoke a mutating webhook within a single admission
	// request (reinvocationPolicy) and on every update.
	r.Spec.ProcessedBy = append(r.Spec.ProcessedBy, "cache-operator")

	// Ensure a managed-by label. This is written through an idempotent helper:
	// it only sets the label when it is absent, so repeated invocation is a no-op.
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if _, ok := r.Labels["managed-by"]; !ok {
		r.Labels["managed-by"] = "cache-operator"
	}

	// Default the tier if the user left it empty. Setting an already-set value
	// to the same value is a no-op, so this is safe under reinvocation.
	if r.Spec.Tier == "" {
		r.Spec.Tier = "standard"
	}
}

// Hub marks v1alpha1 as the conversion hub (single-version CRD; present for scaffolding).
func (r *Tenant) Hub() {}

var _ runtime.Object = &Tenant{}
