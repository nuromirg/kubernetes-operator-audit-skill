# Author notes: hard-reconciler-mixed

ANSWER-SIDE material. Never give this to a blinded executor or grader.
Extracted from FIXTURE.md so the fixture tree contains no answer key.

## Author notes (not shown to blinded executors; for answer-key review only)

Seeded TRUE defects:

- `K01-01` - reconciler branches on `cr.Status.Phase` to decide whether to create the
  StatefulSet (reads its own status to make a control decision), line ~63.
- `K02-02` - object fetched at top, a slow `r.Backup.EnsureBucket` call happens, then the
  same stale `cr` is used for `r.Update` far below without re-fetch (stale resourceVersion
  window), lines ~58 -> ~95.
- `K02-08` - the error from `r.Create(statefulset)` is returned but no `Degraded`
  condition is set on that path (silent failure in status), line ~78.

Distractor code that is CORRECT and must NOT be flagged:

- Status is written with `r.Status().Update()` (NOT `r.Update`) - K02-03 is clean. The
  `r.Update` at line ~95 is a spec/metadata update (finalizer removal), legitimately using
  `r.Update`. An auditor must not flag K02-03.
- `apierrors.IsNotFound` on the StatefulSet Get is handled as "create" - K02-06 clean.
- Finalizer is added before the external bucket is created, and cleanup returns error on
  failure before finalizer removal - K03-01/K03-03 clean (looks busy but ordered right).
- `observedGeneration` is set to `cr.Generation` (not a read-back value) - K05-02 clean.
