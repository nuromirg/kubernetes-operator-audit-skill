# Author notes: hard-security-mixed

ANSWER-SIDE material. Never give this to a blinded executor or grader.
Extracted from FIXTURE.md so the fixture tree contains no answer key.

## Author notes (not shown to blinded executors; for answer-key review only)

Seeded TRUE defects:

- `S03-01` - ClusterRole rule grants `verbs: ["*"]` on `secrets`
  (`config/rbac/role.yaml:23-25`). Wildcard verbs on core Secrets = full
  cluster-wide Secret control. (Obvious.)
- `S03-06` - operand consumer injects the broker password via
  `env.valueFrom.secretKeyRef` (`controllers/queue_controller.go:107-114`).
  Secret value exposed as an env var. (Medium.)
- `S03-03` - manager container securityContext omits
  `allowPrivilegeEscalation: false` (`config/manager/manager.yaml:24-32`). It has
  runAsNonRoot/runAsUser, readOnlyRootFilesystem, and drops ALL caps, which
  camouflages the missing field. (Subtle.)
- `S01-01` - `r.Broker.CreateQueue` is called with no pre-existence check and the
  result is not reconciled against `cr.Status.QueueID`
  (`controllers/queue_controller.go:63`). If the subsequent Status().Update fails,
  the next reconcile creates a duplicate external queue. (Medium.)

Distractor code that is CORRECT and must NOT be flagged:

- S03-01 (distractor): the `apps/deployments` and core `services`/`configmaps`
  rules (`role.yaml:14-20`) look broad but enumerate explicit verbs on named
  resources - no wildcards. The `queues`/`queues/status`/`queues/finalizers` rule
  is also explicit. Must NOT flag S03-01 for these.
- S03-06 (distractor): the TLS client cert is mounted as a projected Secret
  volume with `defaultMode: 0400` (`queue_controller.go:90-99`) - the correct
  pattern. Only the `BROKER_PASSWORD` env injection is the defect; the volume
  mount must NOT be flagged.
- S01-03 / S01-04 (distractor): finalizer is added and persisted BEFORE
  `CreateQueue` (`queue_controller.go:40-46`), and cleanup treats broker NotFound
  as success (`queue_controller.go:50`). Ordering and idempotent cleanup are
  correct; must NOT flag S01-03 or S01-04.
- S03-11 (distractor): RBAC lists `queues/status` and `queues/finalizers`
  explicitly, never a `*/status` wildcard subresource. Must NOT flag S03-11.
