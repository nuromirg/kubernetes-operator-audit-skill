#!/usr/bin/env python3
"""Eval harness: prepare executor run slots and aggregate scores across repeats.

This script does NOT call a model. It (a) lists the work to run - one slot per
(fixture, condition, repeat) with the executor task packet - and (b) after
audit.json files exist in those slots, scores each with score_eval and
aggregates mean recall / variance / reversal across repeats, per condition.

Model runs happen via the Agent tool following evals/README.md. Keeping this
script deterministic makes it unit-testable. Python 3.9+.
"""

import argparse
import json
import statistics
from pathlib import Path

import score_eval
import validate_report as report

ROOT = Path(__file__).resolve().parents[1]
EVAL_DIR = ROOT / "assets" / "evaluation"
KEY_DIR = ROOT / "evals" / "answer-keys"
CONDITIONS = ("with-skill", "without-skill")


def cases():
    """Fixtures that have both a directory and an answer key."""
    out = []
    for key_path in sorted(KEY_DIR.glob("*.json")):
        case_id = key_path.stem
        if (EVAL_DIR / case_id).is_dir():
            out.append(case_id)
    return out


def slot(case_id, condition, repeat):
    return EVAL_DIR / case_id / "runs" / condition / str(repeat)


def report_file(case_id, condition, repeat):
    """The report JSON in a slot. A slot holds either a full `audit.json` or a
    targeted `chapterNN.json`. Return the path if exactly one exists, else None."""
    d = slot(case_id, condition, repeat)
    audit = d / "audit.json"
    if audit.exists():
        return audit
    chapters = sorted(d.glob("chapter*.json"))
    return chapters[0] if len(chapters) == 1 else None


def packet(case_id, condition, repeat):
    """The task packet an executor agent runs for one slot."""
    audit_out = slot(case_id, condition, repeat) / "audit.json"
    skill_line = (
        "Use operator-all-in-one-audit (read skills/operator-all-in-one-audit/SKILL.md and "
        "references/chapter-workflow.md)."
        if condition == "with-skill"
        else "Do NOT use any audit skill or checklist. Audit from your own judgment."
    )
    return (
        f"Audit the operator at assets/evaluation/{case_id}/.\n"
        f"{skill_line}\n"
        f"Read the fixture's FIXTURE.md for the contract and assume-correct scope only.\n"
        f"Produce a report at {audit_out.relative_to(ROOT)} following "
        f"references/report-format.md (full coverage of all catalog IDs).\n"
        f"Validate it with: python scripts/validate_report.py {audit_out.relative_to(ROOT)}\n"
        f"Do NOT read evals/answer-keys/ or evals/README.md scoring section."
    )


def plan(repeats):
    work = []
    for case_id in cases():
        for condition in CONDITIONS:
            for r in range(1, repeats + 1):
                found = report_file(case_id, condition, r)
                work.append(
                    {
                        "case_id": case_id,
                        "condition": condition,
                        "repeat": r,
                        "audit_path": str(slot(case_id, condition, r) / "audit.json"),
                        "exists": found is not None,
                        "report_found": str(found) if found else None,
                        "packet": packet(case_id, condition, r),
                    }
                )
    return work


def aggregate(repeats):
    catalog = report.catalog()
    summary = []
    for case_id in cases():
        key = json.loads(
            (KEY_DIR / case_id).with_suffix(".json").read_text(encoding="utf-8")
        )
        row = {"case_id": case_id, "track": key.get("track"), "conditions": {}}
        for condition in CONDITIONS:
            recalls, fps, passes, missing = [], 0, 0, 0
            for r in range(1, repeats + 1):
                audit_path = report_file(case_id, condition, r)
                if audit_path is None:
                    missing += 1
                    continue
                audit = json.loads(audit_path.read_text(encoding="utf-8"))
                res = score_eval.score(audit, key, catalog)
                recalls.append(res["recall"])
                if res["false_positives"]:
                    fps += 1
                if res["passed"]:
                    passes += 1
            agg = {
                "runs_scored": len(recalls),
                "runs_missing": missing,
                "mean_recall": round(statistics.mean(recalls), 3) if recalls else None,
                "recall_stdev": round(statistics.pstdev(recalls), 3)
                if len(recalls) > 1
                else 0.0,
                "runs_with_false_positive": fps,
                "runs_passed": passes,
                "reversed": bool(recalls)
                and (min(recalls) < key.get("min_recall", 1.0) <= max(recalls)),
            }
            row["conditions"][condition] = agg
        summary.append(row)
    return summary


def main():
    p = argparse.ArgumentParser(description=__doc__)
    sub = p.add_subparsers(dest="command", required=True)
    for name in ("plan", "aggregate"):
        c = sub.add_parser(name)
        c.add_argument("--repeats", type=int, default=3)
    args = p.parse_args()
    try:
        if args.command == "plan":
            print(json.dumps(plan(args.repeats), indent=2))
        else:
            print(json.dumps(aggregate(args.repeats), indent=2))
    except (OSError, ValueError, TypeError) as e:
        print(json.dumps({"error": str(e)}))
        return 2
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
