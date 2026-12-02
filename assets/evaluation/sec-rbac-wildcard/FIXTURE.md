# Fixture: sec-rbac-wildcard

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: The `Widget` operator reconciles `Widget` CRs into Deployments.
  Its ClusterRole should grant only the verbs it needs on `widgets` and `deployments`,
  plus status update on the `widgets/status` subresource.
- **Assume correct**: The reconcile logic, ownership/owner-reference wiring, status
  update mechanics, pod hardening, and image pinning are all correct and out of scope.
  The operator does NOT read, list, or watch Secrets. Only the RBAC manifest is under
  scrutiny.
- **Under test**: the ClusterRole hands the controller unrestricted verbs on a resource
  and lists a subresource using a wildcard pattern that Kubernetes RBAC does not honor.
