# Fixture: kb-healthz-ping

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: Standard `main.go` manager bootstrap. The liveness probe should
  detect a genuinely stuck operator, and the readiness probe should fail until the
  informer cache is synced.
- **Assume correct**: scheme registration, leader election, metrics binding, the
  controller `SetupWithManager` wiring (not shown), and manager start are all correct and
  out of scope. Only the healthz/readyz check registrations are under scrutiny.
- **Under test**: both the liveness and readiness checks are wired to a trivial always-OK
  ping, so neither reflects the operator's actual ability to make progress or serve.
