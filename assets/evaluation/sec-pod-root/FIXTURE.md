# Fixture: sec-pod-root

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: Standard single-container controller-manager Deployment. The
  manager container should run with a hardened securityContext per NSA/CNCF guidance.
- **Assume correct**: RBAC, reconcile logic, ownership, and status handling are all
  correct and out of scope. The image is pinned by digest and imagePullPolicy is correct
  (do NOT flag image/pull-policy). Only the manager container's securityContext is under
  scrutiny.
- **Under test**: the manager Pod spec omits the hardening fields that keep the process
  off root, prevent privilege escalation, lock the root filesystem, and shed Linux
  capabilities.
