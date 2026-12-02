# Isolated chapter execution

The review unit is one chapter. Each chapter context loads only its own rules, investigates the operator, and saves its result before the next pass begins. The coordinator routes work and merges results without re-running the full audit.

## 1. Establish the common packet

Before any chapter pass, save to `scope.md`:
- Repository path, revision (commit SHA), and dirty-state flag
- Operator purpose and primary CRD kinds managed
- Framework and version (controller-runtime, Kubebuilder SDK, Helm, etc.)
- Supported Kubernetes version range
- External systems the operator contacts (cloud APIs, databases, registries)
- Install modes (single-namespace, cluster-wide, OLM)
- Tenant/namespace boundaries and data responsibilities
- Authorized actions (read-only static review; cluster tests require explicit approval)

Run `python scripts/inventory.py /absolute/repo` for read-only file inventory. Run `python scripts/chapter.py plan` to get the chapter assignment table without loading rule text.

Maintain `chapter-progress.json` with one entry per chapter: `chapter`, `check_ids`, `state` (pending/running/reviewed/excluded), `completion`, `report`, and unresolved `handoffs`.

## 2. Chapter assignment

The kubebuilder track leads (chapters 1-8: API/reconciler correctness, the core contract), and the security/supplement track follows (chapters 9-16). Run `python scripts/chapter.py plan` for the authoritative mapping.

| Chapter | Track | Focus | Assigned extended checks | Schedule |
| --- | --- | --- | --- | --- |
| 1: API design and CRD schema | kubebuilder | Spec/status split, types, validation, schema drift | none | First; establishes the API contract |
| 2: Reconciler implementation | kubebuilder | Level convergence, stale reads, status writes, owner refs | none | After ch1 |
| 3: Finalizers and ownership | kubebuilder | Finalizer ordering, cleanup idempotency, adoption | none | After ch1 |
| 4: Watches and predicates | kubebuilder | Owned/external watches, predicate gaps, event completeness | none | After ch1 |
| 5: Conditions, metrics, probes | kubebuilder | Condition semantics, metric registration, readiness/liveness | none | After ch1 |
| 6: Testing and envtest | kubebuilder | Fake vs envtest vs e2e, generated drift, error-path coverage | none | After ch1 |
| 7: OLM packaging | kubebuilder | CSV owned CRDs, upgrade graph, install modes | none | If OLM is used |
| 8: Webhooks and conversion | kubebuilder | Idempotent mutation, failurePolicy, hub-and-spoke conversion | none | If webhooks/multiversion exist |
| 9: External resource lifecycle | security | Idempotency, crash recovery, external create/delete | E-01, E-02, E-03 | Establishes external boundary contract |
| 10: Production blast radius | security | Scale, work queue, metrics cardinality | E-04 | After ch9 |
| 11: Workload hardening | security | RBAC, pod security, secrets | E-05, E-06 | After ch9 |
| 12: Supply chain integrity | security | Image signing, provenance, SBOM | E-07 | After ch9 |
| 13: Observability | security | Traces, structured logs, events | E-08, E-09 | After ch9 |
| 14: Multi-tenancy isolation | security | Cross-namespace refs, cache leaks | E-10 | After ch11 |
| 15: Upgrade safety | security | CRD versioning, migration, rollback | E-11 | After ch9 |
| 16: Synthesis | security | Cross-chapter correlation only | none | Last; after all others |

Default execution order: 1..16 (kubebuilder 1-8, then security 9-16). Chapters may run in parallel after their track's first chapter establishes the common contract. Chapter 16 (synthesis) must run last.

## 3. Fresh context per chapter

With agent delegation: start a fresh worker context per chapter. Give it `scope.md`, `inventory.json`, `chapter-plan.json`, the chapter number, and the task below. The worker loads `SKILL.md`, this workflow, and runs `python scripts/chapter.py context N` to load only its chapter text. It does not load other chapters.

```text
Review chapter N only for the operator in scope.md.
Run: python scripts/chapter.py context N
Inspect relevant source files and record a disposition for every assigned check.
Save findings to chapters/chNN.md and chapters/chNN.json.
Validate: python scripts/chapter.py validate N chapters/chNN.json
Return: paths, compact findings summary, unresolved handoffs to other chapters.
Follow scope.md authorization boundaries. Do not modify the operator or cluster.
```

Send cross-chapter questions as handoffs: include the originating check ID, inspected evidence, snapshot identity, and the receiving chapter. The receiver loads the cited evidence; it does not load the full prior transcript.

If delegation is unavailable: save and checkpoint after each chapter, then reset context for the next.

## 4. Chapter artifact format

`chapters/chNN.json` uses the standard finding/check/test shapes with:
- `scope.mode: "targeted"`, `scope.chapter: N`, `scope.check_ids`: IDs owned by this chapter
- `checks`: only IDs assigned to this chapter by `chapter.py plan`
- Finding IDs prefixed with chapter: `CH01-F001`, `CH03-F001`, etc.

`chapters/chNN.md`: compact summary, per-check evidence, findings, blockers, handoffs.

Validate: `python scripts/chapter.py validate N chapters/chNN.json`

## 5. Synthesis (chapter 16)

Chapter 16 consumes compact summaries from chapters 1-15. It does not re-read full chapter transcripts. Coordinator:
- Merges `checks` arrays into final `audit.json` (one record per check ID)
- Deduplicates findings by location and root cause; unions `check_ids`
- Resolves contradictions by reopening the affected chapter in a fresh context
- Runs `python scripts/validate_report.py audit.json` on the final merged report

Set `scope.completion` from actual dispositions: `incomplete` while inspection remains; `blocked` for genuine missing artifacts; `complete` when no in-scope unknown remains.
