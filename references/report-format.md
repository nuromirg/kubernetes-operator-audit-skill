# Audit report contract

For chapter passes use the partial-report scope defined in chapter-workflow.md and validate with `scripts/chapter.py validate N`. Full coverage applies to the selected skill catalog in the final report. Design covers 54 `K*` checks, security covers 78 `S*`/`E-*` checks, and all-in-one covers all 132. Individual workers report only their chapter's assigned controls.

## Human report: audit.md

1. Scope: repository/revision/dirty state, framework/version, Kubernetes matrix, external systems contacted, install method, namespace/tenant boundaries, data responsibilities, exclusions and authorization.
2. Verdict: concise risk summary across all chapters. State static-only/partially-verified/runtime-verified scenarios explicitly. Do not produce a numeric health score.
3. Findings sorted by impact: ID; check IDs; severity; title; exact file and line range; contract violated; reachable failure scenario; evidence and confidence; minimal fix; regression test criterion.
4. Coverage: all check IDs mapped to pass/fail/unknown/not_applicable with justification and evidence. Deduplicate findings spanning multiple controls.
5. Executed verification: commands, environment, exit codes, artifact paths. List not-run scenarios and blockers separately.
6. Next steps: concrete fixes for confirmed defects; smallest tests to resolve unknowns; synthesis findings requiring combined remediation.

## Severity

- critical: supported scenario can destroy irrecoverable data, compromise broad trust boundaries, or enable cluster-wide privilege escalation.
- high: sustained outage, privilege boundary break, broken upgrades or deletion, serious reachable data loss, undetectable duplicate external resource creation.
- medium: bounded correctness/availability/operability defect with a feasible workaround.
- low: limited operational or maintenance problem.
- info: optional improvement; not a correctness or security failure.

Severity is not confidence. `confirmed`, `probable`, `needs_validation` describe evidence quality. A high-impact hypothesis without a verified path is a risk/unknown, not a confirmed defect.

## Machine report: audit.json

Top-level keys:

- `scope`: `repository`, `revision`, `mode` (full/targeted), `completion` (incomplete/blocked/complete), `limitations` array.
- `checks`: one record per selected skill catalog ID. Use `--track design`, `--track security`, or `--track all` when validating a final report in the source checkout. Installed validators default to their bundled catalogs.
- `findings`: array of finding objects.
- `tests`: array of test records (may be empty for static-only audits).

Check record:

```json
{
  "id": "S01-02",
  "status": "fail",
  "reason": "External resource ID not persisted before error return at reconcile.go:94",
  "evidence": [
    "controllers/reconcile.go:88-94: externalAPI.Create() result not written to status before early return"
  ]
}
```

Finding record:

```json
{
  "id": "F-001",
  "check_ids": ["S01-02", "S01-03"],
  "severity": "high",
  "title": "External resource ID not persisted before crash - duplicate resources on restart",
  "location": "controllers/reconcile.go:88-94",
  "scenario": "externalAPI.Create() succeeds at line 89; network error at line 93 before status.Update(); operator restarts; next reconcile finds no ID in status and calls Create() again, creating a second resource",
  "evidence": [
    "controllers/reconcile.go:88-94: status.Update not called on error path"
  ],
  "confidence": "confirmed",
  "remediation": "Call status.Update() with the new resource ID before any return path after Create(); retry status update on conflict",
  "verification": "Test: inject error after Create() before status.Update(); verify second reconcile does not create a second resource"
}
```

Every `unknown` requires a `resolution` object:

```json
{
  "id": "S04-01",
  "status": "unknown",
  "reason": "No release workflow found in repository",
  "resolution": {
    "category": "missing_artifact",
    "inspected_evidence": [
      ".github/workflows/: directory absent; Makefile has no release target"
    ],
    "missing_requirement": "Release workflow or CI configuration showing image build and push steps",
    "next_action": "Obtain CI/CD configuration from the team; check if builds happen in a separate repository"
  }
}
```

## Finding/check consistency

| Finding type                                                     | Linked check statuses                                            |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| Confirmed defect: non-info severity, confidence=confirmed        | Every linked check must be `fail`                                |
| Risk: non-info severity, confidence=probable or needs_validation | `unknown`, or `fail` backed by separate confirmed defect         |
| Optional improvement: severity=info                              | `pass`, `unknown`, or `fail` backed by separate confirmed defect |

Every `fail` check needs at least one confirmed defect. Risks cannot establish failure alone.
