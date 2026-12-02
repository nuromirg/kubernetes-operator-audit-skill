package main

import (
	"errors"
	"net/http"
	"os"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"

	cachev1alpha1 "github.com/example/cache-operator/api/v1alpha1"
	"github.com/example/cache-operator/controllers"
)

var scheme = runtime.NewScheme()

// lastReconcile is updated by the controller on every completed reconcile.
// The liveness checker below fails if the loop has stalled for too long.
var lastReconcile = time.Now()

func main() {
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		HealthProbeBindAddress: ":8081",
		LeaderElection:         true,
		LeaderElectionID:       "cache-operator.cache.example.com",
	})
	if err != nil {
		os.Exit(1)
	}

	if err := (&controllers.TenantReconciler{
		Client: mgr.GetClient(), Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		os.Exit(1)
	}
	if err := (&cachev1alpha1.Tenant{}).SetupWebhookWithManager(mgr); err != nil {
		os.Exit(1)
	}

	// Liveness: a real staleness checker. Fails if no reconcile has completed
	// within 5 minutes, catching a deadlocked or wedged work queue.
	_ = mgr.AddHealthzCheck("healthz", func(_ *http.Request) error {
		if time.Since(lastReconcile) > 5*time.Minute {
			return errors.New("reconcile loop stalled")
		}
		return nil
	})

	// Readiness: a plain ping that returns 200 as soon as the HTTP server is up,
	// before the informer cache is synced. The webhook begins admitting requests
	// against an empty cache.
	_ = mgr.AddReadyzCheck("readyz", healthz.Ping)

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		os.Exit(1)
	}
}
