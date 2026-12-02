package controllers

import (
	"context"

	"k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	storagev1alpha1 "github.com/example/bucket-operator/api/v1alpha1"
	"github.com/example/bucket-operator/pkg/storage"
)

const bucketFinalizer = "storage.example.com/bucket"

type BucketReconciler struct {
	client.Client
	Scheme  *runtime.Scheme
	Storage storage.Client
}

func (r *BucketReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	bucket := &storagev1alpha1.Bucket{}
	if err := r.Get(ctx, req.NamespacedName, bucket); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Deletion handling (assume correct).
	if !bucket.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(bucket, bucketFinalizer) {
			// Cleanup is idempotent: an already-deleted bucket (NotFound) is success.
			if err := r.Storage.DeleteBucket(ctx, bucket.Status.BucketID); err != nil && !storage.IsNotFound(err) {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(bucket, bucketFinalizer)
			if err := r.Update(ctx, bucket); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Provision the external bucket. No pre-existence check: every reconcile that
	// reaches here issues a fresh CreateBucket, and status.BucketID is never consulted.
	externalID, err := r.Storage.CreateBucket(ctx, bucket.Spec.Region, bucket.Name)
	if err != nil {
		return ctrl.Result{}, err
	}
	logger.Info("provisioned external bucket", "region", bucket.Spec.Region)

	// Register cleanup only after the external object already exists.
	controllerutil.AddFinalizer(bucket, bucketFinalizer)
	if err := r.Update(ctx, bucket); err != nil {
		// externalID is still only in a local variable here; it is lost on this return.
		return ctrl.Result{}, err
	}

	bucket.Status.BucketID = externalID
	bucket.Status.Phase = "Ready"
	if err := r.Status().Update(ctx, bucket); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *BucketReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&storagev1alpha1.Bucket{}).
		Complete(r)
}
