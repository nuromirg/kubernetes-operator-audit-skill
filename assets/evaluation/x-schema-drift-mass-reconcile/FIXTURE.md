# Fixture: x-schema-drift-mass-reconcile

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Queue` operator reconciles `Queue` CRs. The CRD is
  generated from `*_types.go` via `make manifests` and committed under
  `config/crd/bases`. The spec includes a `maxRetries` field with a bounded valid range.
  On manager startup the controller should not stampede the API server.
- **Assume correct**: RBAC, ownership, finalizers (none), status subresource wiring, and
  the reconcile body itself are all correct and out of scope. The committed CRD was
  generated from an earlier revision of the types. Two things are under scrutiny: the
  type definitions / generated schema, and the startup reconcile behavior.
- **Under test**: a bounded spec field carries no schema validation and the committed CRD
  has drifted from the current type definitions (it predates a newly added field); and the
  manager force-requeues every existing CR the moment it starts.
