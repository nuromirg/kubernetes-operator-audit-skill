package controllers

import (
	"context"

	"k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	appsv1alpha1 "github.com/example/queue-operator/api/v1alpha1"
)

type QueueReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *QueueReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	queue := &appsv1alpha1.Queue{}
	if err := r.Get(ctx, req.NamespacedName, queue); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}
	// ... reconcile body (assume correct) ...
	queue.Status.Phase = "Ready"
	if err := r.Status().Update(ctx, queue); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *QueueReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Runnable that force-enqueues every existing Queue the instant the manager
	// starts. On a large fleet this fires thousands of concurrent reconciles at
	// once and 429s the API server during every rollout.
	if err := mgr.Add(manager.RunnableFunc(func(ctx context.Context) error {
		var list appsv1alpha1.QueueList
		if err := r.List(ctx, &list); err != nil {
			return err
		}
		for i := range list.Items {
			q := &list.Items[i]
			r.enqueue(event.GenericEvent{Object: q})
		}
		return nil
	})); err != nil {
		return err
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.Queue{}).
		Complete(r)
}
