# Fixture: kb-webhook-paired

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Workload` kind has a mutating admission webhook with two
  defaulting routines. `MutateA` ensures a sidecar entry is present in the pod spec.
  `MutateB` ensures a `managed-by` label is set. Kubernetes may reinvoke mutating
  webhooks, so each routine must be idempotent (re-running on an already-mutated object
  is a no-op).
- **Assume correct**: webhook registration, failurePolicy, TLS, namespaceSelector, and
  the validating webhook (none here) are all correct and out of scope. Only the
  idempotency of the two mutation routines is under scrutiny.
- **Under test**: one of the two defaulting routines mutates unconditionally so that
  reinvocation duplicates its effect; the other guards its change correctly. The audit
  must flag exactly the non-idempotent one and leave the correct one alone.
