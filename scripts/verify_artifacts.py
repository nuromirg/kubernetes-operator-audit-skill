#!/usr/bin/env python3
"""Verify every committed eval run artifact is contract-valid. Deterministic; no LLM.

Classifies each JSON under assets/evaluation/*/runs/ and validates it:
  - scope.mode == "full"                 -> validate against the full 132-ID catalog
  - scope.mode == "targeted", one chapter -> validate against that chapter's IDs
  - scope.mode == "targeted", merged      -> validate against its own scope.check_ids
  - anything else (free-form findings.json) -> skipped (graded by the blinded grader,
    not the report validator)

Exit nonzero if any contract-bound artifact fails. Python 3.9+.
"""
import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import validate_report as report
import chapter

ROOT = HERE.parent
RUNS = ROOT / 'assets' / 'evaluation'


def classify_and_validate(path, catalog):
    try:
        doc = json.loads(path.read_text(encoding='utf-8'))
    except (OSError, ValueError) as e:
        return ('error', [f'unreadable: {e}'])
    scope = doc.get('scope') if isinstance(doc, dict) else None
    if not isinstance(scope, dict):
        return ('skip', ['no scope object (free-form findings)'])
    mode = scope.get('mode')
    if mode == 'full':
        return ('full', report.validate(doc, catalog))
    if mode == 'targeted':
        ch = scope.get('chapter')
        if isinstance(ch, int):
            return ('targeted-chapter', chapter.validate(doc, ch))
        ids = scope.get('check_ids')
        if isinstance(ids, list) and ids:
            return ('targeted-merged', report.validate(doc, ids))
        return ('error', ['targeted report has neither scope.chapter nor scope.check_ids'])
    return ('skip', [f'unrecognized mode: {mode!r}'])


def main():
    catalog = report.catalog()
    files = sorted(RUNS.glob('*/runs/**/*.json'))
    if not files:
        print('no run artifacts found')
        return 0
    failures = 0
    counts = {}
    for f in files:
        kind, errors = classify_and_validate(f, catalog)
        counts[kind] = counts.get(kind, 0) + 1
        rel = f.relative_to(ROOT)
        if kind in ('skip',):
            continue
        if errors:
            failures += 1
            print(f'INVALID [{kind}] {rel}')
            for e in errors[:5]:
                print(f'    - {e}')
    summary = ', '.join(f'{k}={v}' for k, v in sorted(counts.items()))
    print(f'checked {len(files)} artifacts ({summary})')
    if failures:
        print(f'{failures} artifact(s) failed contract validation')
        return 1
    print('all contract-bound artifacts are valid')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
