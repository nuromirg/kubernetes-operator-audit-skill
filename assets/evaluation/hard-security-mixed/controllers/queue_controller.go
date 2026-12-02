package controllers

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	queuev1alpha1 "github.com/example/queue-operator/api/v1alpha1"
	"github.com/example/queue-operator/pkg/broker"
)

const queueFinalizer = "queue.example.com/finalizer"

type QueueReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Broker broker.Client
}

func (r *QueueReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	cr := &queuev1alpha1.Queue{}
	if err := r.Get(ctx, req.NamespacedName, cr); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Finalizer is added (and persisted) before the external broker queue is
	// created, so a crash cannot orphan the external resource.
	if cr.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(cr, queueFinalizer) {
			controllerutil.AddFinalizer(cr, queueFinalizer)
			if err := r.Update(ctx, cr); err != nil {
				return ctrl.Result{}, err
			}
		}
	} else {
		if controllerutil.ContainsFinalizer(cr, queueFinalizer) {
			// Cleanup treats a 404 from the broker as success (already gone).
			if err := r.Broker.DeleteQueue(ctx, cr.Status.QueueID); err != nil && !broker.IsNotFound(err) {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(cr, queueFinalizer)
			return ctrl.Result{}, r.Update(ctx, cr)
		}
		return ctrl.Result{}, nil
	}

	// Create the external broker queue. No pre-existence check and the returned
	// ID is not consulted against status: every reconcile after a status-write
	// failure issues another CreateQueue, provisioning a duplicate broker queue.
	queueID, err := r.Broker.CreateQueue(ctx, cr.Spec.Topic)
	if err != nil {
		return ctrl.Result{}, err
	}
	cr.Status.QueueID = queueID

	dep := renderDeployment(cr)
	ctrl.SetControllerReference(cr, dep, r.Scheme)
	if err := r.Create(ctx, dep); err != nil && !apierrors.IsAlreadyExists(err) {
		return ctrl.Result{}, err
	}

	if err := r.Status().Update(ctx, cr); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("reconciled queue", "namespace", cr.Namespace, "name", cr.Name)
	return ctrl.Result{}, nil
}

// renderDeployment builds the operand consumer workload for a Queue.
func renderDeployment(cr *queuev1alpha1.Queue) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: cr.Name + "-consumer", Namespace: cr.Namespace},
		Spec: appsv1.DeploymentSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					Volumes: []corev1.Volume{
						{
							// TLS client cert mounted as a projected secret volume (correct).
							Name: "broker-tls",
							VolumeSource: corev1.VolumeSource{
								Secret: &corev1.SecretVolumeSource{
									SecretName:  cr.Spec.TLSSecret,
									DefaultMode: ptr(int32(0400)),
								},
							},
						},
					},
					Containers: []corev1.Container{
						{
							Name:  "consumer",
							Image: "registry.example.com/consumer:v2",
							VolumeMounts: []corev1.VolumeMount{
								{Name: "broker-tls", MountPath: "/etc/broker/tls", ReadOnly: true},
							},
							Env: []corev1.EnvVar{
								{
									// Broker password injected as an environment variable
									// from a Secret: visible in `kubectl describe pod` and
									// /proc/self/environ.
									Name: "BROKER_PASSWORD",
									ValueFrom: &corev1.EnvVarSource{
										SecretKeyRef: &corev1.SecretKeySelector{
											LocalObjectReference: corev1.LocalObjectReference{Name: cr.Spec.CredentialsSecret},
											Key:                  "password",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func ptr[T any](v T) *T { return &v }

func (r *QueueReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&queuev1alpha1.Queue{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}
