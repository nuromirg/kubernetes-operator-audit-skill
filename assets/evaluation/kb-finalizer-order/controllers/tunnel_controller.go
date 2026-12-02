package controllers

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	netv1alpha1 "github.com/example/tunnel-operator/api/v1alpha1"
	"github.com/example/tunnel-operator/pkg/vpn"
)

const tunnelFinalizer = "net.example.com/tunnel"

type TunnelReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	VPN    vpn.Client
}

func (r *TunnelReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	tunnel := &netv1alpha1.Tunnel{}
	if err := r.Get(ctx, req.NamespacedName, tunnel); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// External tunnel name is derived from the CR UID -> unique, no adoption.
	tunnelName := fmt.Sprintf("tunnel-%s", tunnel.UID)

	if !tunnel.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(tunnel, tunnelFinalizer) {
			// Teardown error is discarded; the finalizer is removed regardless,
			// so a failed teardown leaves the external tunnel orphaned.
			_ = r.VPN.DeleteTunnel(ctx, tunnelName)
			controllerutil.RemoveFinalizer(tunnel, tunnelFinalizer)
			if err := r.Update(ctx, tunnel); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Create the external tunnel first, then register the cleanup hook. A crash
	// between CreateTunnel and the finalizer Update orphans the tunnel.
	if err := r.VPN.CreateTunnel(ctx, tunnelName, tunnel.Spec.PeerAddress); err != nil {
		return ctrl.Result{}, err
	}

	controllerutil.AddFinalizer(tunnel, tunnelFinalizer)
	if err := r.Update(ctx, tunnel); err != nil {
		return ctrl.Result{}, err
	}

	tunnel.Status.Phase = "Established"
	if err := r.Status().Update(ctx, tunnel); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *TunnelReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&netv1alpha1.Tunnel{}).
		Complete(r)
}
