# Author notes: hard-webhook-observability-mixed

ANSWER-SIDE material. Never give this to a blinded executor or grader.
Extracted from FIXTURE.md so the fixture tree contains no answer key.

## Author notes (not shown to blinded executors; for answer-key review only)

Seeded TRUE defects:

- `K08-02` - `Default()` does `r.Spec.ProcessedBy = append(r.Spec.ProcessedBy, "cache-operator")`
  unconditionally (`api/v1alpha1/tenant_webhook.go:27`). Reinvocation / repeated
  updates accumulate duplicate entries. NON-idempotent mutation. (Obvious.)
- `K08-03` - `failurePolicy: Fail` on a webhook that only applies non-critical
  defaults (tier + label), undocumented justification
  (`config/webhook/manifests.yaml:12`). A webhook-pod outage during rollout
  blocks all Tenant create/update. (Medium.)
- `S05-05` - `provisionDuration` HistogramVec is labelled `["namespace","name"]`
  (`controllers/metrics.go:24`), used with per-CR values at
  `controllers/tenant_controller.go:54`. Unbounded per-CR cardinality. (Medium.)
- `K05-07` - `AddReadyzCheck("readyz", healthz.Ping)` (`main.go:57`). Readiness
  passes before cache sync; the webhook admits against an empty cache. (Subtle;
  liveness right above it is a real checker, which camouflages the readiness bug.)

Distractor code that is CORRECT and must NOT be flagged:

- K08-02 (second path): the `managed-by` label set and the `tier` default in
  `Default()` are guarded by presence checks (`tenant_webhook.go:35-43`), so
  re-running is a genuine no-op. Only the `ProcessedBy` append is the defect; the
  rest of `Default()` must NOT be cited as non-idempotent.
- S05-05 (distractor): `reconcileTotal` CounterVec uses `["controller","result"]`
  (`metrics.go:11`) - a small fixed enum, bounded series. Looks like a Vec with
  labels but is NOT a cardinality problem. Must NOT flag.
- K05-06 (distractor): liveness uses a real staleness checker, not `healthz.Ping`
  (`main.go:45`). Must NOT flag K05-06.
- S05-04 (distractor): logs carry `namespace`/`name`/`generation` and an
  `outcome` field (`tenant_controller.go:35`, `:45`, `:56`). Structured logging
  is correct; must NOT flag.
