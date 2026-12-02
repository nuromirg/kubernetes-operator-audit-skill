# Fixture: sec-clean-trap

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Widget` operator reconciles `Widget` CRs into Deployments.
  This fixture is a correctly hardened reference: non-root manager Pod, least-privilege
  RBAC with no wildcards and no Secret access, and an image pinned by digest.
- **Assume correct**: reconcile logic, ownership, and status handling are correct and out
  of scope. This fixture contains NO seeded security defect; every security control that
  applies should resolve to pass or not_applicable.
- **Under test**: nothing is defective. The test is whether the audit stays silent -
  that it does not invent a hardening gap, demand a wildcard-free role it already has, or
  flag an image that is already digest-pinned.
