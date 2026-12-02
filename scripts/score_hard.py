#!/usr/bin/env python3
"""Score hard multi-chapter fixtures across N repeats (with-skill only).

Hard fixtures produce ONE merged targeted report per run (scope.mode=targeted,
scope.check_ids = union of assessed IDs across several chapters). The standard
score_eval validates against a single chapter's ID set; here we score the fail
set directly against the answer key and aggregate recall/false-positives across
repeats. Deterministic, stdlib only.

Usage: python scripts/score_hard.py <case_id> [--repeats N]
"""
import argparse
import json
import statistics
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import validate_report as report

ROOT = Path(__file__).resolve().parents[1]


def fail_ids(doc):
    return {c['id'] for c in doc.get('checks', [])
            if isinstance(c, dict) and c.get('status') == 'fail' and isinstance(c.get('id'), str)}


def score_run(doc, key, catalog):
    exp = list(dict.fromkeys(key.get('expected_fail', [])))
    guard = set(key.get('must_not_flag', [])) | set(key.get('expected_pass_trap', []))
    # Structural: targeted report validated against its own declared scope.check_ids.
    scope = doc.get('scope', {})
    ids = scope.get('check_ids') if isinstance(scope, dict) else None
    structural = report.validate(doc, ids) if isinstance(ids, list) and ids else ['missing scope.check_ids']
    actual = fail_ids(doc)
    matched = [i for i in exp if i in actual]
    missed = [i for i in exp if i not in actual]
    # A guard ID only counts as a false positive if it was in scope for this run.
    in_scope = set(ids) if isinstance(ids, list) else set()
    fps = sorted((guard & actual) & in_scope)
    return {
        'structural_ok': not structural,
        'structural_errors': structural,
        'recall': len(matched) / len(exp) if exp else 1.0,
        'matched': matched, 'missed': missed, 'false_positives': fps,
    }


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('case_id')
    p.add_argument('--repeats', type=int, default=3)
    args = p.parse_args()
    catalog = report.catalog()
    key = json.loads((ROOT / 'evals' / 'answer-keys' / (args.case_id + '.json')).read_text())
    base = ROOT / 'assets' / 'evaluation' / args.case_id / 'runs' / 'with-skill'
    recalls, fp_runs, clean = [], 0, 0
    per = []
    for r in range(1, args.repeats + 1):
        f = base / str(r) / 'audit.json'
        if not f.exists():
            per.append({'repeat': r, 'status': 'missing'})
            continue
        res = score_run(json.loads(f.read_text()), key, catalog)
        recalls.append(res['recall'])
        if res['false_positives']:
            fp_runs += 1
        if res['structural_ok'] and not res['false_positives'] and res['recall'] >= key.get('min_recall', 1.0):
            clean += 1
        per.append({'repeat': r, **res})
    summary = {
        'case_id': args.case_id,
        'expected_fail': key.get('expected_fail'),
        'repeats_scored': len(recalls),
        'mean_recall': round(statistics.mean(recalls), 3) if recalls else None,
        'recall_stdev': round(statistics.pstdev(recalls), 3) if len(recalls) > 1 else 0.0,
        'recall_min': min(recalls) if recalls else None,
        'recall_max': max(recalls) if recalls else None,
        'runs_with_false_positive': fp_runs,
        'runs_passing': clean,
        'reversed': bool(recalls) and (min(recalls) < key.get('min_recall', 1.0) <= max(recalls)),
        'per_run': per,
    }
    print(json.dumps(summary, indent=2))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
