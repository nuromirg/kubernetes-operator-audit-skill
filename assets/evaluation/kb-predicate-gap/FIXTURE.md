# Fixture: kb-predicate-gap

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Gateway` operator reconciles `Gateway` CRs, uses a
  finalizer `net.example.com/gateway` for cleanup, and watches a referenced TLS Secret so
  it re-renders config when the certificate rotates.
- **Assume correct**: RBAC, ownership, status handling, the finalizer cleanup logic
  itself (error handling and ordering), and the reconcile body are all correct and out of
  scope. Only the event-filter/predicate configuration in `SetupWithManager` is under
  scrutiny.
- **Under test**: a generation-based event filter is installed builder-wide, which drops
  the metadata-only events a finalizer relies on, and the same generation-based filter is
  applied to a Secret whose data updates do not bump generation.
