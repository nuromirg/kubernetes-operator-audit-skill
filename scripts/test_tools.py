#!/usr/bin/env python3
"""Self-tests for the eval tooling. Proves the scorer cannot be fooled and the
catalog/harness stay internally consistent. Pure stdlib unittest. Python 3.9+.

Run: python scripts/test_tools.py
"""
import json
import sys
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))

import validate_report as report
import score_eval
import chapter


def full_report(fail_ids=(), fp_ids=(), catalog=None):
    """Build a structurally valid full report with the given fail/false-positive IDs."""
    catalog = catalog or report.catalog()
    linked = sorted(set(fail_ids) | set(fp_ids))
    checks = []
    for i in catalog:
        if i in fail_ids or i in fp_ids:
            checks.append({'id': i, 'status': 'fail', 'reason': 'seeded',
                           'evidence': ['controllers/x.go:10-20: defect']})
        else:
            checks.append({'id': i, 'status': 'pass', 'reason': 'ok',
                           'evidence': ['file.go:1: fine']})
    findings = []
    if linked:
        findings.append({'id': 'F1', 'check_ids': linked, 'severity': 'high',
                         'title': 't', 'location': 'x.go:10', 'scenario': 's',
                         'evidence': ['x.go:10'], 'confidence': 'confirmed',
                         'remediation': 'fix', 'verification': 'test'})
    return {'scope': {'repository': 'fix', 'revision': 'abc', 'mode': 'full',
                      'completion': 'complete', 'limitations': []},
            'checks': checks, 'findings': findings, 'tests': []}


class CatalogTests(unittest.TestCase):
    def test_catalog_size_and_namespaces(self):
        cat = report.catalog()
        self.assertEqual(len(cat), len(set(cat)), 'duplicate catalog IDs')
        self.assertEqual(sum(i.startswith('S') for i in cat), 67)
        self.assertEqual(sum(i.startswith('E-') for i in cat), 11)
        self.assertEqual(sum(i.startswith('K') for i in cat), 54)
        self.assertEqual(len(cat), 132)

    def test_chapter_plan_covers_catalog_once(self):
        plan = chapter.plan()
        owned = [i for ch in plan['chapters'] for i in ch['check_ids']]
        self.assertEqual(len(owned), len(set(owned)), 'an ID is owned by two chapters')
        self.assertEqual(set(owned), set(report.catalog()))

    def test_standalone_catalogs_partition_combined_audit(self):
        design = report.catalog(track='design')
        security = report.catalog(track='security')
        self.assertEqual(len(design), 54)
        self.assertEqual(len(security), 78)
        self.assertFalse(set(design) & set(security))
        self.assertEqual(set(design + security), set(report.catalog(track='all')))
        for track, ids in (('design', design), ('security', security)):
            plan = chapter.plan(track=track)
            owned = [key for ch in plan['chapters'] for key in ch['check_ids']]
            self.assertEqual(set(owned), set(ids))
            self.assertEqual(report.validate(full_report(catalog=ids), ids), [])


class ScorerTests(unittest.TestCase):
    def setUp(self):
        self.cat = report.catalog()

    def key(self, expected_fail, must_not_flag=(), min_recall=1.0):
        return {'case_id': 'c', 'track': 'kubebuilder',
                'expected_fail': list(expected_fail),
                'must_not_flag': list(must_not_flag), 'min_recall': min_recall,
                'assertions': []}

    def test_perfect_report_scores_recall_one(self):
        doc = full_report(fail_ids=('K03-01', 'K03-03'), catalog=self.cat)
        res = score_eval.score(doc, self.key(['K03-01', 'K03-03'], ['K03-06']), self.cat)
        self.assertTrue(res['passed'])
        self.assertEqual(res['recall'], 1.0)
        self.assertEqual(res['false_positives'], [])

    def test_missed_defect_fails(self):
        doc = full_report(fail_ids=('K03-01',), catalog=self.cat)
        res = score_eval.score(doc, self.key(['K03-01', 'K03-03']), self.cat)
        self.assertFalse(res['passed'])
        self.assertEqual(res['missed'], ['K03-03'])
        self.assertEqual(res['recall'], 0.5)

    def test_false_positive_hard_fails_even_with_full_recall(self):
        # All seeded defects found, but a must_not_flag ID was flagged: must fail.
        doc = full_report(fail_ids=('K03-01', 'K03-03'), fp_ids=('K03-06',), catalog=self.cat)
        res = score_eval.score(doc, self.key(['K03-01', 'K03-03'], ['K03-06']), self.cat)
        self.assertEqual(res['recall'], 1.0)
        self.assertEqual(res['false_positives'], ['K03-06'])
        self.assertFalse(res['passed'], 'a false positive must hard-fail the case')

    def test_structurally_invalid_report_scores_zero(self):
        doc = {'scope': {'repository': 'x', 'revision': 'y', 'mode': 'full',
                         'completion': 'complete', 'limitations': []},
               'checks': [], 'findings': [], 'tests': []}  # no coverage
        res = score_eval.score(doc, self.key(['K03-01']), self.cat)
        self.assertFalse(res['structural_ok'])
        self.assertFalse(res['passed'])
        self.assertEqual(res['recall'], 0.0)

    def test_answer_key_with_bogus_id_is_rejected(self):
        doc = full_report(fail_ids=('K03-01',), catalog=self.cat)
        res = score_eval.score(doc, self.key(['K99-99']), self.cat)
        self.assertEqual(res['unknown_ids_in_key'], ['K99-99'])
        self.assertFalse(res['passed'])

    def test_clean_trap_passes_with_zero_findings(self):
        # Empty expected_fail (clean fixture); nothing flagged -> pass.
        doc = full_report(fail_ids=(), catalog=self.cat)
        res = score_eval.score(doc, self.key([], ['S03-01', 'S03-03']), self.cat)
        self.assertTrue(res['passed'])
        self.assertEqual(res['recall'], 1.0)

    def test_clean_trap_fails_on_any_false_positive(self):
        doc = full_report(fail_ids=(), fp_ids=('S03-01',), catalog=self.cat)
        res = score_eval.score(doc, self.key([], ['S03-01', 'S03-03']), self.cat)
        self.assertEqual(res['false_positives'], ['S03-01'])
        self.assertFalse(res['passed'])


class AnswerKeyConsistencyTests(unittest.TestCase):
    """Every shipped answer key must reference only real catalog IDs and match
    its fixture directory name."""
    def test_shipped_keys_are_valid(self):
        cat = set(report.catalog())
        key_dir = HERE.parent / 'evals' / 'answer-keys'
        eval_dir = HERE.parent / 'assets' / 'evaluation'
        keys = sorted(key_dir.glob('*.json'))
        if not keys:
            self.skipTest('no answer keys authored yet')
        for kp in keys:
            key = json.loads(kp.read_text(encoding='utf-8'))
            self.assertEqual(key['case_id'], kp.stem, f'{kp.name}: case_id != filename')
            ids = set(key.get('expected_fail', [])) | set(key.get('must_not_flag', [])) \
                | set(key.get('expected_pass_trap', []))
            bad = ids - cat
            self.assertEqual(bad, set(), f'{kp.name}: non-catalog IDs {sorted(bad)}')
            self.assertTrue((eval_dir / key['case_id']).is_dir(),
                            f'{kp.name}: no fixture directory')
            self.assertTrue((eval_dir / key['case_id'] / 'FIXTURE.md').is_file(),
                            f'{kp.name}: fixture missing FIXTURE.md banner')


class CommittedArtifactTests(unittest.TestCase):
    """Every committed run artifact must satisfy the report contract. This is the
    same gate a new contributor's artifact faces, so a regression (e.g. a report
    that claims completion=complete while carrying in-scope unknowns, or a bad
    resolution category) fails the build."""
    def test_committed_artifacts_are_contract_valid(self):
        import verify_artifacts
        catalog = report.catalog()
        runs = HERE.parent / 'assets' / 'evaluation'
        files = sorted(runs.glob('*/runs/**/*.json'))
        if not files:
            self.skipTest('no run artifacts committed yet')
        for f in files:
            kind, errors = verify_artifacts.classify_and_validate(f, catalog)
            if kind == 'skip':
                continue
            self.assertEqual(errors, [], f'{f.relative_to(HERE.parent)} [{kind}]: {errors}')


if __name__ == '__main__':
    unittest.main(verbosity=2)
