package controllers

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	netv1alpha1 "github.com/example/gateway-operator/api/v1alpha1"
)

const gatewayFinalizer = "net.example.com/gateway"

type GatewayReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *GatewayReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	gw := &netv1alpha1.Gateway{}
	if err := r.Get(ctx, req.NamespacedName, gw); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	if !gw.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(gw, gatewayFinalizer) {
			if err := r.teardown(ctx, gw); err != nil {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(gw, gatewayFinalizer)
			if err := r.Update(ctx, gw); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	if !controllerutil.ContainsFinalizer(gw, gatewayFinalizer) {
		controllerutil.AddFinalizer(gw, gatewayFinalizer)
		if err := r.Update(ctx, gw); err != nil {
			return ctrl.Result{}, err
		}
	}
	// ... render config from the referenced TLS Secret (assume correct) ...
	return ctrl.Result{}, nil
}

func (r *GatewayReconciler) teardown(ctx context.Context, gw *netv1alpha1.Gateway) error {
	// Cleanup logic assumed correct and out of scope.
	return nil
}

func (r *GatewayReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&netv1alpha1.Gateway{}).
		// Builder-wide generation filter: the finalizer add (metadata-only, no
		// generation bump) and the later DeletionTimestamp set are both filtered out,
		// so cleanup never runs. The same predicate is applied to the Secret watch,
		// whose data rotations never change generation, so cert rotation is missed.
		WithEventFilter(predicate.GenerationChangedPredicate{}).
		Watches(
			&corev1.Secret{},
			handler.EnqueueRequestsFromMapFunc(r.mapSecretToGateway),
			builderWithPredicates(predicate.GenerationChangedPredicate{}),
		).
		Complete(r)
}
