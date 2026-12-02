# Fixture: kb-status-update

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Report` operator reconciles `Report` CRs and records
  progress in `status.Phase`. The CRD has the status subresource enabled.
- **Assume correct**: RBAC, ownership, finalizers (none used), watches/predicates, and
  the reconcile control flow are all correct and out of scope. The object is freshly
  fetched at the top of Reconcile, so resourceVersion is current. Only the mechanism used
  to persist the status change is under scrutiny.
- **Under test**: the controller writes a status-only change through the full-object
  update call instead of the status subresource writer.
