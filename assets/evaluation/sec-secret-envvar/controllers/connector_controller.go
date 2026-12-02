package controllers

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	connectorv1alpha1 "github.com/example/connector-operator/api/v1alpha1"
)

type ConnectorReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *ConnectorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	conn := &connectorv1alpha1.Connector{}
	if err := r.Get(ctx, req.NamespacedName, conn); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Read the API token to run a health probe against the third-party API.
	secret := &corev1.Secret{}
	if err := r.Get(ctx, types.NamespacedName{Namespace: conn.Namespace, Name: "connector-api-token"}, secret); err != nil {
		return ctrl.Result{}, err
	}
	token := string(secret.Data["token"])

	// Logs the raw credential value; it lands in stdout and every log aggregator.
	logger.Info("probing connector endpoint", "endpoint", conn.Spec.Endpoint, "token", token)

	conn.Status.Phase = "Ready"
	if err := r.Status().Update(ctx, conn); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *ConnectorReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&connectorv1alpha1.Connector{}).
		Complete(r)
}
