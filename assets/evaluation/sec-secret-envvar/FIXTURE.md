# Fixture: sec-secret-envvar

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Connector` operator reconciles a `Connector` CR into an
  operand Deployment that talks to a third-party API. The operand needs the API token
  stored in a Secret, and the controller reads the same token to perform a health probe.
- **Assume correct**: RBAC, ownership, status handling, the operator's own Pod hardening,
  and image pinning are all correct and out of scope. The Secret itself, its creation,
  and the reconcile control flow are correct. Only how the token Secret reaches the
  operand container and how the controller handles the token value in code are under
  scrutiny.
- **Under test**: the operand Pod template exposes the credential to the workload through
  an injection mechanism that leaks it into pod descriptions and process environment, and
  the controller emits the raw credential value through its logger.
