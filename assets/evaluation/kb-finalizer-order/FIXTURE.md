# Fixture: kb-finalizer-order

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Tunnel` operator provisions one external VPN tunnel per
  `Tunnel` CR and uses a finalizer `net.example.com/tunnel` to tear the tunnel down on
  deletion. The external tunnel name is derived deterministically from the CR UID, so
  there is no adoption of pre-existing resources.
- **Assume correct**: RBAC, ownership, status subresource wiring, the external client,
  and the predicate/watch configuration are all correct and out of scope. Status updates
  use `Status().Update()`. The external tunnel name is unique per CR UID, so adoption
  concerns do not apply. Only finalizer ordering and the cleanup error path are under
  scrutiny.
- **Under test**: the cleanup hook is registered only after the external tunnel already
  exists, and the deletion path discards the teardown call's error before removing the
  finalizer.
