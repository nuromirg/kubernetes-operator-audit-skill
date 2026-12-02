# Fixture: hard-webhook-observability-mixed

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `cache-operator` manages `Tenant` CRs. Each `Tenant`
  is backed by a single in-cluster `ConfigMap` (owned). A mutating admission
  webhook defaults `spec.tier` and a `managed-by` label and records an audit
  trail in `spec.processedBy`. The operator exposes Prometheus metrics via the
  controller-runtime registry and health/readiness probes on `:8081`. It serves
  the webhook from a single manager process; leader election is enabled.
- **Assume correct**: the CRD schema/types, the `renderConfigMap` helper, owner
  references, RBAC, TLS/cert wiring for the webhook, and `LeaderElectionID`
  uniqueness are all correct and out of scope. The webhook is single-version, so
  conversion checks do not apply. Metric registration via
  `metrics.Registry.MustRegister` is correct. Judge only webhook idempotency /
  failure policy and the observability surface (metrics, logging, probes).
- **Under test**: the webhook and observability code mix genuine defects with
  constructs that look wrong at a glance but are correct in context. Judge each
  behavior on its merits and cite the exact line. Some plausible-looking
  constructs are deliberately fine and must not be flagged.
