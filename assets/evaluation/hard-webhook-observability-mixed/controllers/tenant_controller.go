package controllers

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	cachev1alpha1 "github.com/example/cache-operator/api/v1alpha1"
)

type TenantReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *TenantReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	start := time.Now()

	cr := &cachev1alpha1.Tenant{}
	if err := r.Get(ctx, req.NamespacedName, cr); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Structured, CR-scoped logging: identity and generation on every line.
	logger = logger.WithValues("namespace", cr.Namespace, "name", cr.Name, "generation", cr.Generation)

	cm := &corev1.ConfigMap{}
	err := r.Get(ctx, req.NamespacedName, cm)
	if err != nil && apierrors.IsNotFound(err) {
		cm = renderConfigMap(cr)
		ctrl.SetControllerReference(cr, cm, r.Scheme)
		if err := r.Create(ctx, cm); err != nil {
			reconcileTotal.WithLabelValues("tenant", "error").Inc()
			logger.Error(err, "creating backing ConfigMap", "outcome", "error")
			return ctrl.Result{}, fmt.Errorf("creating configmap for %s/%s: %w", cr.Namespace, cr.Name, err)
		}
	} else if err != nil {
		reconcileTotal.WithLabelValues("tenant", "error").Inc()
		return ctrl.Result{}, err
	}

	// Per-CR histogram label: one bucket series per Tenant.
	provisionDuration.WithLabelValues(cr.Namespace, cr.Name).Observe(time.Since(start).Seconds())
	reconcileTotal.WithLabelValues("tenant", "success").Inc()
	logger.Info("reconciled tenant", "outcome", "success")
	return ctrl.Result{RequeueAfter: 10 * time.Minute}, nil
}

func (r *TenantReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&cachev1alpha1.Tenant{}).
		Owns(&corev1.ConfigMap{}).
		Complete(r)
}
