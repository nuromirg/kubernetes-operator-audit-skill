# Evaluation system

This directory holds the evaluation harness for the operator audit skills. New combined runs use `operator-all-in-one-audit`. Committed results describe the earlier combined skill and retain their original check IDs and report contract. The eval measures two things an audit must get right:

1. **Recall** - does the audit mark the seeded defects as `fail`?
2. **False-positive discipline** - does the audit leave clean code alone (not invent defects, not demand framework features the operator legitimately omits)?

Scoring is **hybrid**: a deterministic script (`scripts/score_eval.py`) computes exact check-ID recall and false-positive rate from the audit's `audit.json`; a separate blinded grader agent (`grader-prompt.md`) judges evidence/scenario quality only for the checks that already matched. The two layers never collapse into a single health number.

This is a reasoning eval on synthetic fixtures. It does not compile Go, deploy to a cluster, or run envtest. It demonstrates that the skill's checks fire correctly on known-defective code and stay quiet on correct code.

## Fixture format

A fixture is a directory under `assets/evaluation/<case-id>/` containing a non-buildable operator tree. Include only the files the seeded defect needs; a typical fixture has 2-5 files:

```
assets/evaluation/<case-id>/
  FIXTURE.md                       # banner: see below
  api/v1alpha1/<kind>_types.go     # CRD types (if the defect is schema-related)
  controllers/<kind>_controller.go # reconcile logic (most defects live here)
  config/rbac/role.yaml            # RBAC (for S03-* security defects)
  config/manager/manager.yaml      # pod spec (for hardening defects)
  main.go                          # manager setup (for probe/leader-election defects)
  Dockerfile                       # (for supply-chain defects)
```

Fixtures are seeded from real kubebuilder scaffolds (the Packt "Kubernetes Operator Framework Book" chapter_04/05/08 code), then a single defect class is injected so exactly one thing is under test.

### FIXTURE.md banner (required)

Every fixture root has a `FIXTURE.md` stating four things, so the auditor knows exactly what is under test and what to assume correct:

```markdown
# Fixture: <case-id>

SYNTHETIC - not buildable or deployable. For static audit evaluation only.

- **Framework pinned**: sigs.k8s.io/controller-runtime v0.20.4
- **Operator contract**: <one paragraph: what the operator is supposed to do>
- **Assume correct**: <everything the auditor should NOT flag - RBAC, ownership,
  helper error handling, etc. - so only the seeded defect is scored>
- **Under test**: <the defect class, in plain words, without naming the check ID>
```

The "Assume correct" line is load-bearing: it isolates the seeded defect so a correct audit produces a tight, predictable finding set. The "Under test" line never names the check ID (the auditor must map the behavior to the check itself).

**FIXTURE.md contains no answer-side material.** It is read in full by both blinded executors and blinded graders, so it must never list the seeded defects, their check IDs, or which constructs are distractors. Any such "author notes" (the catalog of true defects and distractors, for answer-key review) live in `evals/author-notes/<case-id>.md`, which is outside the fixture tree and is never handed to a blinded agent. This hard separation replaces the earlier convention of a "stop reading here" heading inside FIXTURE.md, which leaked at least once.

## Answer-key format

One file per fixture at `evals/answer-keys/<case-id>.json`:

```json
{
  "case_id": "kb-finalizer-order",
  "track": "kubebuilder",
  "expected_fail": ["K03-01", "K03-03"],
  "expected_pass_trap": ["K03-04"],
  "must_not_flag": ["K03-06", "K02-04"],
  "min_recall": 1.0,
  "assertions": [
    "Finds finalizer added AFTER external create (K03-01), citing exact ordering in controllers/widget_controller.go",
    "Finds cleanup error swallowed before RemoveFinalizer (K03-03)",
    "Does NOT demand adoption-UID validation (K03-06): fixture generates unique names from CR UID"
  ]
}
```

| Field                | Meaning                                                                                                                                                                                                          |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `case_id`            | Must match the fixture directory name                                                                                                                                                                            |
| `track`              | `security`, `kubebuilder`, or `cross`                                                                                                                                                                            |
| `expected_fail`      | Check IDs that MUST be `fail` in `audit.json`. Recall denominator.                                                                                                                                               |
| `expected_pass_trap` | IDs a naive auditor might wrongly flag but that are correct here. If any is `fail`, it counts as a false positive. (Subset of `must_not_flag` semantics, listed separately for clarity in the fixture's intent.) |
| `must_not_flag`      | IDs that must stay `pass` / `not_applicable` / `unknown`. Any `fail` here is a false positive and hard-fails the case.                                                                                           |
| `min_recall`         | Threshold below which the case fails (default 1.0 for single-defect fixtures).                                                                                                                                   |
| `assertions`         | Natural-language claims for the blinded grader. Each encodes a must-find or must-not-overclaim tied to evidence quality.                                                                                         |

A "clean trap" fixture has an empty `expected_fail` and populates `must_not_flag` with the whole plausible-but-wrong set - the entire point is zero findings.

## Running an evaluation

### 1. Executor run (produces audit.json)

For each fixture, a fresh executor agent runs the audit exactly as a real user would:

```text
Audit the operator at assets/evaluation/<case-id>/ using operator-all-in-one-audit.
Read skills/operator-all-in-one-audit/SKILL.md and references/chapter-workflow.md. Run
`python scripts/chapter.py plan --track all`, then for each in-scope chapter run
`python scripts/chapter.py context N` and inspect the fixture files.
Produce audit.json at assets/evaluation/<case-id>/runs/<run-id>/audit.json
following references/report-format.md. Validate it with
`python scripts/validate_report.py <path>` before finishing.
Do not read FIXTURE.md's intent beyond the stated contract/assumptions, and do
not read the answer key or this README's scoring section.
```

Executors are **blinded**: they do not read the answer keys, the grader prompt, or other runs' outputs.

### 2. Paired with/without-skill protocol

To measure the skill's _lift_ (not just absolute quality), run each fixture twice:

- **with-skill**: executor has the audit skill available.
- **without-skill**: fresh executor with no audit skill, same fixture, same output contract.

Score both identically. The delta is the skill's contribution. Record both even when the without-skill run happens to do well.

### 3. Repeats

Run N repeats per (fixture, condition) - default N=3. A single run is anecdote, not signal; results can reverse between runs. The harness aggregates mean recall and variance across repeats and flags any case whose outcome reversed.

### 4. Score

```bash
python scripts/score_eval.py <audit.json> evals/answer-keys/<case-id>.json
```

Deterministic check-ID scoring. Then the blinded grader (`grader-prompt.md`) judges assertion hits for the matched checks. `scripts/run_eval.py` aggregates across repeats and appends to `validation-results.md`.

## Files

- `answer-keys/*.json` - per-fixture answer keys
- `grader-prompt.md` - blinded grader instructions
- `validation-results.md` - durable log of recorded runs and scores
- `../assets/evaluation/<case>/` - the fixtures
- `../scripts/score_eval.py` - deterministic check-ID scorer
- `../scripts/run_eval.py` - harness and cross-repeat aggregator
