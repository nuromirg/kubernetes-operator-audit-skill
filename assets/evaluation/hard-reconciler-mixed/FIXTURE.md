# Fixture: hard-reconciler-mixed

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Cache` operator reconciles `Cache` CRs into a managed
  Redis-like `StatefulSet` plus a headless `Service`. It uses a finalizer
  `cache.example.com/finalizer` to deprovision an external backup bucket (via `r.Backup`)
  before the StatefulSet is removed. Status carries conditions and `observedGeneration`.
  The operator supports many `Cache` CRs across namespaces in a single manager.
- **Assume correct**: the CRD schema/types, RBAC manifests, the `Service` rendering, and
  the external backup client (`r.Backup`) behaving as documented are all correct and out
  of scope. The manager wiring in `SetupWithManager` is correct (owned types are watched).
  Scrutinize ONLY the reconcile body in `controllers/cache_controller.go`.
- **Under test**: the reconcile body mixes several genuine defects with code that looks
  wrong at a glance but is actually correct. Judge each behavior on its merits; cite the
  exact line. Some plausible-looking constructs are deliberately fine and must not be
  flagged.
