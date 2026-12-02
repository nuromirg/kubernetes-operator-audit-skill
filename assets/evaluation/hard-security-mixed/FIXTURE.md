# Fixture: hard-security-mixed

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `queue-operator` manages `Queue` CRs. For each
  `Queue` it provisions an external message-broker queue (via `r.Broker`) and
  renders an in-cluster consumer `Deployment` that connects to the broker using
  a TLS client cert and a password, both stored in Secrets. It uses a finalizer
  `queue.example.com/finalizer` to deprovision the external queue on delete. The
  manager runs in a dedicated namespace with a pinned image.
- **Assume correct**: the CRD schema/types, the broker client's documented
  behavior (`r.Broker`), owner references, the finalizer ordering and idempotent
  cleanup, the manager image pin/pull policy, and `LeaderElectionID` are all
  correct and out of scope. There is no admission webhook. Scrutinize the RBAC
  manifest, the manager Pod securityContext, the operand Pod template's secret
  handling, and the external-resource creation path in the reconciler.
- **Under test**: the manifests and reconciler mix genuine hardening /
  least-privilege / external-lifecycle defects with code that looks suspicious
  but is correct in context. Judge each behavior on its merits and cite the
  exact line. Some plausible-looking constructs are deliberately fine and must
  not be flagged.
