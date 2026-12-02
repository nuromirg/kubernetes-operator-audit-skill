package controllers

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
	// reconcileTotal counts reconciles by controller and outcome. The label set
	// is a small fixed enum (result is one of success|error|requeue), so the
	// series count is bounded regardless of how many Tenant CRs exist.
	reconcileTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "tenant_reconcile_total",
			Help: "Total reconciles by outcome.",
		},
		[]string{"controller", "result"},
	)

	// provisionDuration is a histogram of external provisioning latency. It is
	// labelled per-CR with namespace and name so each Tenant gets its own set
	// of buckets.
	provisionDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "tenant_provision_duration_seconds",
			Help:    "External provisioning latency per Tenant.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"namespace", "name"},
	)
)

func init() {
	metrics.Registry.MustRegister(reconcileTotal, provisionDuration)
}
