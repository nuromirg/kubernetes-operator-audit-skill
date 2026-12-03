---
name: operator-all-in-one-audit
description: Run a combined Kubernetes operator design, security, and production-reliability audit. Use for a comprehensive operator review with one reconciled report covering both audit skills.
disable-model-invocation: true
metadata:
  version: "1.0.0"
---

# Operator all-in-one audit

Coordinate [operator-design-audit](../operator-design-audit/SKILL.md) and [operator-security-audit](../operator-security-audit/SKILL.md) against one repository snapshot. Both workflows are bundled with this skill so it can run independently. The final report covers all 132 checks.

## Workflow

1. Read [chapter execution](../../references/chapter-workflow.md). Establish one `scope.md` and `inventory.json` containing repository/revision/dirty state, purpose, framework/version, Kubernetes matrix, CRDs, external systems, install modes, tenant boundaries, and authorized actions. Run `python3 scripts/inventory.py /absolute/repo` and save its output.
2. Run `python3 scripts/chapter.py plan --track all` and save `chapter-plan.json`. Read the design workflow and complete chapters 1-8, saving and validating chapter artifacts. Preserve unresolved handoffs for the security pass.
3. Read the security workflow and complete chapters 9-15 using the common scope and relevant design evidence. Run chapter 16 last with compact summaries of all selected chapters. Each pass loads its own assigned rules.
4. Merge chapter check records and verification results into `audit.json`. Deduplicate findings by location and root cause and union their check IDs. Reopen evidence when findings disagree. Correlate API/reconciler behavior with privilege, external lifecycle, observability, and upgrade risks. Assign severity from the reachable combined scenario.
5. Produce one `audit.md` using the [report contract](../../references/report-format.md). Run `python3 scripts/validate_report.py --track all audit.json`. Represent unresolved cross-track handoffs as actionable unknowns and set `scope.completion` from actual dispositions. A complete audit has no in-scope unknowns.

The coordinator owns the combined report and cross-track reconciliation. Chapter 16 retains the security track's `S08-*` controls, evaluated against all available evidence during a combined audit.

For a request limited to one track, follow that track's workflow and validate against its catalog. For a mixed subset, use `scope.mode: "targeted"` and selected IDs in `scope.check_ids`. Represent excluded IDs in the combined catalog as `unknown` with an `out_of_scope` resolution.
