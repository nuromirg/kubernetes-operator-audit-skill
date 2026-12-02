# Extended checks

These checks complement the chapter rules. They cover cross-cutting concerns that do not fit neatly into one chapter and require synthesis across multiple dimensions.

## Chapter assignment

| ID               | Assigned chapter               |
| ---------------- | ------------------------------ |
| E-01, E-02, E-03 | Chapter 1 (external lifecycle) |
| E-04             | Chapter 2 (blast radius)       |
| E-05, E-06       | Chapter 3 (hardening)          |
| E-07             | Chapter 4 (supply chain)       |
| E-08, E-09       | Chapter 5 (observability)      |
| E-10             | Chapter 6 (multi-tenancy)      |
| E-11             | Chapter 7 (upgrade safety)     |

## E-01 - Idempotency key or stable external name prevents duplicate creation

Check whether the operator uses a stable, deterministic identifier when calling external APIs. The identifier must be derivable from the CR's immutable fields (namespace, name, UID, or a hash thereof) so that retrying a failed create returns the existing resource rather than creating a new one. Fail when the operator generates a random UUID at creation time and does not persist it before the first return path; two runs with the same CR produce two external resources.

## E-02 - Status write failure is retried, not silently dropped

After creating an external resource, the operator must write its identity to status. Trace the error path from `status.Update()` failure back to the work queue: if a conflict error causes immediate return without retry, the status write is lost. Fail when the operator returns without retrying the status write on `apierrors.IsConflict`; the next reconcile cannot find the resource ID and creates a duplicate. Correct behavior: retry the status write (refetch, re-apply the new field, update again) before returning to the work queue.

## E-03 - Finalizer removal is atomic with successful cleanup verification

The finalizer must not be removed until cleanup is verified complete. Trace the code path from cleanup execution to `controllerutil.RemoveFinalizer()`: if the cleanup function returns without an error on a partial cleanup, and the finalizer is removed, the external resource is orphaned permanently. Fail when cleanup errors are swallowed before finalizer removal, or when cleanup is a best-effort fire-and-forget call. Correct behavior: treat cleanup errors as reconcile errors; only remove finalizer after cleanup returns success or confirmed NotFound.

## E-04 - Initial reconcile burst on operator startup does not overwhelm the API server

On startup, the controller-runtime manager enqueues all existing CRs. With a large fleet this produces a burst of concurrent reconciles. Trace the initial reconcile path: does the operator have logic that makes startup reconciles expensive (external API calls, full resource tree fetches, database queries)? Fail when startup triggers O(N) expensive operations simultaneously where N is the fleet size, and no rate limiting or burst control is applied. Verify that `MaxConcurrentReconciles` and work queue rate limiting are configured to bound the startup burst.

## E-05 - Service account token projection uses bounded expiry

If the operator mounts a service account token via projected volume, verify that `expirationSeconds` is set to a value appropriate for the security model (default 3600s is usually acceptable; much longer values are a risk). Fail when `expirationSeconds` is absent (inherits the cluster default, which may be very long) and the token is used to access sensitive external systems. Correct behavior: explicitly set expiry; rotate tokens on expiry.

## E-06 - Operator does not create Pods with `privileged: true` or `hostPID: true`

Grep operand Pod templates for `securityContext.privileged: true`, `hostPID: true`, `hostNetwork: true`, `hostIPC: true`. Fail when any of these appear without documented operational necessity; privileged Pods can escape container isolation and access host resources. Correct behavior: document the operational requirement; use the minimum privilege needed; request exception review for any privileged operand.

## E-07 - Build provenance is verifiable end-to-end from source commit to running image

Verify that it is possible to trace the running operator image back to a specific source commit. This requires: the image to be tagged with the commit SHA or a semantic version tied to a commit; the CI workflow to record the source ref in image labels or OCI annotations; the released image to have a provenance attestation signed by the build system identity. Fail when any link in this chain is broken: untagged images, unsigned releases, or workflows that do not record the source ref.

## E-08 - Reconcile duration histogram is exposed and alertable

Verify that the operator exposes `controller_runtime_reconcile_duration_seconds` or an equivalent histogram metric, and that the P99 reconcile duration is observable from the metrics endpoint. Fail when reconcile duration is not measured; a deadlocked reconcile goroutine is indistinguishable from a healthy slow reconcile without this metric. Correct behavior: expose the histogram; document the expected P99 and set an alert threshold.

## E-09 - Log sampling or rate limiting is not applied to error-level logs

Some operators apply sampling to reduce log volume. Verify that error-level and warning-level log lines are never sampled away. Fail when a sampler is applied uniformly to all log levels; a reconcile error that fires once per hour may be sampled out and never appear in the log stream, making the failure undetectable. Correct behavior: apply sampling only to debug and info levels; pass all error/warning logs through unconditionally.

## E-10 - Operator validates that CR-referenced ServiceAccounts exist in the allowed namespace

If the operator accepts a `spec.serviceAccountRef` or creates workloads with a user-specified service account, it must validate that the referenced account exists and is in the expected namespace before using it. Fail when the operator accepts any service account name from spec and creates Pods with it; a tenant can reference a privileged service account from another namespace and have the operator run workloads with that SA's token. Correct behavior: validate SA existence and namespace; reject cross-namespace references via admission webhook.

## E-11 - Incompatible upgrade paths are detected and blocked at admission

For upgrades that are known to be incompatible (e.g., a field type change, a required new field, a storage version bump that cannot round-trip), the operator should provide a validating webhook that rejects the upgrade before it can damage existing CRs. Fail when a known-incompatible upgrade path is documented but no admission gate prevents it; a user upgrading from v1 to v2 may corrupt their CRs silently. Correct behavior: detect incompatible stored objects at admission time; surface the incompatibility as a clear error with upgrade instructions.
