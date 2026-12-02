package controllers

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	cachev1alpha1 "github.com/example/cache-operator/api/v1alpha1"
	"github.com/example/cache-operator/pkg/backup"
)

const cacheFinalizer = "cache.example.com/finalizer"

type CacheReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Backup backup.Client
}

func (r *CacheReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	cr := &cachev1alpha1.Cache{}
	if err := r.Get(ctx, req.NamespacedName, cr); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Deletion handling (assume correct): finalizer added before bucket creation below,
	// cleanup error blocks finalizer removal.
	if !cr.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(cr, cacheFinalizer) {
			if err := r.Backup.DeleteBucket(ctx, cr.Status.BucketID); err != nil {
				return ctrl.Result{}, fmt.Errorf("deprovision backup bucket: %w", err)
			}
			controllerutil.RemoveFinalizer(cr, cacheFinalizer)
			if err := r.Update(ctx, cr); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	if !controllerutil.ContainsFinalizer(cr, cacheFinalizer) {
		controllerutil.AddFinalizer(cr, cacheFinalizer)
		if err := r.Update(ctx, cr); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Ensure the external backup bucket exists. This is a slow remote call.
	bucketID, err := r.Backup.EnsureBucket(ctx, cr.Namespace, cr.Name)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Decide whether the StatefulSet needs creating.
	sts := &appsv1.StatefulSet{}
	err = r.Get(ctx, req.NamespacedName, sts)
	needCreate := false
	if err != nil && apierrors.IsNotFound(err) {
		needCreate = true
	} else if err != nil {
		return ctrl.Result{}, err
	}

	// Only provision if we have not already recorded that we are past the Pending phase.
	if cr.Status.Phase == "" || cr.Status.Phase == "Pending" {
		if needCreate {
			sts = renderStatefulSet(cr)
			if err := ctrl.SetControllerReference(cr, sts, r.Scheme); err != nil {
				return ctrl.Result{}, err
			}
			if err := r.Create(ctx, sts); err != nil {
				return ctrl.Result{}, err
			}
		}
	}

	svc := &corev1.Service{}
	err = r.Get(ctx, req.NamespacedName, svc)
	if err != nil && apierrors.IsNotFound(err) {
		svc = renderService(cr)
		if err := ctrl.SetControllerReference(cr, svc, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.Create(ctx, svc); err != nil {
			meta.SetStatusCondition(&cr.Status.Conditions, metav1.Condition{
				Type: "Degraded", Status: metav1.ConditionTrue, Reason: "ServiceFailed",
				Message: err.Error(), LastTransitionTime: metav1.Now(),
			})
			_ = r.Status().Update(ctx, cr)
			return ctrl.Result{}, err
		}
	} else if err != nil {
		return ctrl.Result{}, err
	}

	// Record progress. cr was fetched at the top; EnsureBucket above may have taken
	// seconds, during which another writer could have updated the object.
	cr.Status.BucketID = bucketID
	cr.Status.Phase = "Ready"
	cr.Status.ObservedGeneration = cr.Generation
	meta.SetStatusCondition(&cr.Status.Conditions, metav1.Condition{
		Type: "Ready", Status: metav1.ConditionTrue, Reason: "Provisioned",
		Message: "cache provisioned", LastTransitionTime: metav1.Now(),
	})
	if err := r.Status().Update(ctx, cr); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("reconciled cache", "bucket", bucketID)
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

func (r *CacheReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&cachev1alpha1.Cache{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Complete(r)
}
