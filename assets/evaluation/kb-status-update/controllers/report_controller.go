package controllers

import (
	"context"

	"k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	reportv1alpha1 "github.com/example/report-operator/api/v1alpha1"
)

type ReportReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *ReportReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	report := &reportv1alpha1.Report{}
	if err := r.Get(ctx, req.NamespacedName, report); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// ... reconcile work produces the current phase ...
	report.Status.Phase = "Completed"

	// Status-only change written through the full-object Update: this writes spec+status
	// in one call, needs user-facing spec RBAC, and races with user/GitOps spec updates.
	if err := r.Update(ctx, report); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *ReportReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&reportv1alpha1.Report{}).
		Complete(r)
}
