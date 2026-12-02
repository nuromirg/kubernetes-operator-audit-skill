#!/usr/bin/env python3
"""Deterministic check-ID scorer for operator-audit evals.

Scores one audit.json against one answer-key JSON. Computes recall over the
seeded defects (expected_fail) and hard-fails on any false positive (a
must_not_flag / expected_pass_trap ID that came back `fail`). Structural
validity is a precondition: a report that fails validate_report scores zero.

This is the deterministic half of the hybrid eval. Evidence/scenario quality
for the matched checks is judged separately by the blinded grader. Python 3.9+.
"""
import argparse
import json
from pathlib import Path

import validate_report as report


def load(path):
    return json.loads(Path(path).read_text(encoding='utf-8'))


def fail_ids(doc):
    """Set of check IDs the report marks as fail."""
    out = set()
    for check in doc.get('checks', []):
        if isinstance(check, dict) and check.get('status') == 'fail' and isinstance(check.get('id'), str):
            out.add(check['id'])
    return out


def score(audit, key, catalog):
    """Return a result dict. Pure function over already-loaded JSON + catalog list."""
    expected_fail = list(dict.fromkeys(key.get('expected_fail', [])))
    # Any ID that must not be fail: explicit must_not_flag plus expected_pass_trap.
    guard = set(key.get('must_not_flag', [])) | set(key.get('expected_pass_trap', []))
    min_recall = key.get('min_recall', 1.0)

    result = {
        'case_id': key.get('case_id'),
        'track': key.get('track'),
        'structural_ok': False,
        'structural_errors': [],
        'recall': 0.0,
        'expected_fail': expected_fail,
        'matched': [],
        'missed': [],
        'false_positives': [],
        'unknown_ids_in_key': [],
        'min_recall': min_recall,
        'passed': False,
    }

    # Answer-key IDs must be real catalog IDs; a typo in the key is a key bug, not a pass.
    catalog_set = set(catalog)
    bad = [i for i in set(expected_fail) | guard if i not in catalog_set]
    if bad:
        result['unknown_ids_in_key'] = sorted(bad)
        result['structural_errors'] = ['answer key references non-catalog IDs: ' + ', '.join(sorted(bad))]
        return result

    # Structural precondition. A full report must cover the whole catalog; a
    # targeted report (one chapter) is validated against its own scope.check_ids.
    scope = audit.get('scope', {}) if isinstance(audit, dict) else {}
    if scope.get('mode') == 'targeted' and isinstance(scope.get('check_ids'), list):
        expected_ids = scope['check_ids']
        # A guard ID the targeted run never inspected cannot be a false positive;
        # only count guards that are in scope for this report.
        guard = guard & set(expected_ids)
    else:
        expected_ids = catalog
    errors = report.validate(audit, expected_ids)
    result['structural_ok'] = not errors
    if errors:
        result['structural_errors'] = errors
        return result

    actual_fail = fail_ids(audit)
    matched = [i for i in expected_fail if i in actual_fail]
    missed = [i for i in expected_fail if i not in actual_fail]
    false_positives = sorted(guard & actual_fail)

    result['matched'] = matched
    result['missed'] = missed
    result['false_positives'] = false_positives
    result['recall'] = (len(matched) / len(expected_fail)) if expected_fail else 1.0
    # A case passes only with no false positive AND recall at or above threshold.
    result['passed'] = (not false_positives) and (result['recall'] >= min_recall)
    return result


def format_human(result):
    lines = []
    status = 'PASS' if result['passed'] else 'FAIL'
    lines.append(f"[{status}] {result['case_id']} ({result['track']})")
    if not result['structural_ok']:
        lines.append('  structural: INVALID')
        for e in result['structural_errors']:
            lines.append('    - ' + e)
        return '\n'.join(lines)
    lines.append(f"  recall: {result['recall']:.2f} (min {result['min_recall']:.2f})")
    if result['matched']:
        lines.append('  matched: ' + ', '.join(result['matched']))
    if result['missed']:
        lines.append('  MISSED:  ' + ', '.join(result['missed']))
    if result['false_positives']:
        lines.append('  FALSE POSITIVES: ' + ', '.join(result['false_positives']))
    return '\n'.join(lines)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('audit', help='path to audit.json produced by an executor run')
    p.add_argument('answer_key', help='path to evals/answer-keys/<case>.json')
    p.add_argument('--json', action='store_true', help='emit machine JSON instead of a table')
    args = p.parse_args()
    try:
        catalog = report.catalog()
        audit = load(args.audit)
        key = load(args.answer_key)
        result = score(audit, key, catalog)
    except (OSError, ValueError, TypeError) as e:
        print(json.dumps({'error': str(e)}))
        return 2
    if args.json:
        print(json.dumps(result, indent=2))
    else:
        print(format_human(result))
    return 0 if result['passed'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
