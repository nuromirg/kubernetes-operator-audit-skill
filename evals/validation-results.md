# Validation results

Durable log of recorded eval runs. Each entry is a snapshot: skill version, fixtures exercised, scores, and what was NOT exercised. Append new sections; do not overwrite history.

A result here is evidence that the skill's checks fire correctly on known-defective code and stay quiet on correct code. It is NOT a certificate of operator correctness, nor a statistically powered benchmark.

## Methodology

- **Fixtures**: synthetic, non-buildable operator trees under `assets/evaluation/<case>/`, each seeding one defect class (or deliberately clean). See `evals/README.md`.
- **Scoring is hybrid**: `scripts/score_eval.py` computes deterministic check-ID recall and hard-fails on any `must_not_flag` false positive; a blinded grader (`evals/grader-prompt.md`) judges evidence quality for matched checks separately. The two never collapse into one number.
- **Blinded executors**: each run is produced by a fresh agent that reads only the fixture and the skill rules - never the answer keys, the grader prompt, or other runs.
- **Paired protocol**: with-skill vs. without-skill runs on the same fixture measure the skill's lift.
- **Repeats**: default N=3 per (fixture, condition). A single run is anecdote; results can reverse between runs. `scripts/run_eval.py aggregate` reports mean recall, stdev, and a reversal flag.

## Note - skill v1.2.0 - chapter renumber (kubebuilder leads)

As of v1.2.0 the chapter ordering changed: the **kubebuilder track now leads (chapters 1-8)** and the **security/supplement track follows (chapters 9-16)**. Previously security was 1-8 and kubebuilder 9-16. Reference files kept their on-disk names (`references/kb/ch01..08`, `references/ch01..08`); only the `chapter.py` number→file mapping, the workflow table, and SKILL.md changed.

**Impact on prior eval results: none to the scores.** All scoring (`score_eval.py`, `score_hard.py`) keys on check IDs (K*/S*/E*), not chapter numbers, so every recorded recall/false-positive number above remains valid and reproduces identically after the renumber (verified: 10/10 self-tests, all hard-fixture N=3 scores unchanged). The 12 historical targeted run artifacts under `assets/evaluation/*/runs/` were **migrated** to the new numbering: each had its `scope.chapter` updated and its `chapterNN.json` filename renamed to the new number, derived from the check-ID family it actually audited (e.g. `kb-status-update` K02 went from chapter 10 → chapter 2; `sec-rbac-wildcard` S03 went from 3 → 11; the cross fixture's two halves to ch1/K01 and ch15/S07). After migration all 12 pass `chapter.py validate` against their new numbers (they could not before), and all scores reproduce unchanged. The `full-audit/1/audit.json` is full-mode (no `scope.chapter`) and needed no migration.

---

First end-to-end exercise of a COMPLETE audit: one merged report covering all 132 catalog IDs with `scope.mode: "full"`, run through the synthesis step and the full `validate_report.py` gate (not the per-chapter validator). Fixture: `hard-security-mixed` (broadest file set - CRD, RBAC, manager pod spec, controller with external lifecycle). Report at `runs/full-audit/1/audit.json`.

### Result - verified independently (not just the executor's self-report)

- **`validate_report.py`: valid, 132/132 coverage, 0 errors** (re-run by the coordinator, not taken on the agent's word).
- **Tally**: 37 pass, 19 fail, 33 unknown, 43 not_applicable.
- **All 4 seeded defects still caught in full context**: S01-01, S03-01, S03-03, S03-06. Zero distractor false positives (S01-03/S01-04/S03-11 stayed clean). The full audit found the same defects the targeted run did, plus genuine extras (S01-02/E-02 unpersisted ID, S02-09 no resource limits, S04-06 mutable image tag, S05-04/06/08 observability gaps, S06-02 ClusterRole-where-Role-suffices).
- **4 synthesis findings (S08-\*)** are real cross-chapter correlations, not filler - e.g. S08-01 links ch1's duplicate-create (S01-01/02) with ch3's env-var credential exposure (S03-06) into a combined credential-plus-lifecycle risk.
- **43 not_applicable** cover genuinely absent subjects with real reasons (no webhook → K08-_; no OLM bundle → K07-_; no Dockerfile/CI/go.mod → most S04-* and E-07; no tests → K06-*; single CRD version → S07-01/04/06).

### The completion-hygiene bug is fixed in this path

The targeted hard-security runs declared `completion: "complete"` while carrying in-scope `unknown` checks - the hygiene miss flagged in the prior run. The full-audit run got it **right**: `completion: "incomplete"`, honestly, because 33 in-scope checks remain `unknown` (manager bootstrap `main.go`, CI, Dockerfile/go.mod, CRD bases, full `config/` overlay are not in the self-contained fixture), each with a well-formed `resolution`. Verified: completion is `incomplete` AND unknowns exist, so the claim is consistent. The `validate_report.py` `complete`-gate (no in-scope unknown permitted under `complete`) is doing its job; a correct full audit of a partial fixture is honestly `incomplete`, not `complete`.

### What this establishes / limits

- The synthesis/merge path produces a schema-valid, fully-covered, honestly-completed report with substantive cross-chapter findings. This was the last unexercised path in the harness.
- Still one fixture, one run (N=1) on this path - it validates the mechanism, not a distribution. The recall/false-positive result (4/4 seeded, 0 FP) matches the targeted and paired runs, so no regression from merging.
- Not yet checked: that two independent full-audit runs agree on the unknown/NA boundary (the 33-unknown split depends on how aggressively a run treats absent artifacts as not_inspected vs not_applicable). Worth an N=2 confirmation before trusting the exact tally.

### Grader blinding hardened

The earlier convention put answer-side "Author notes" (the list of seeded defects and distractors) inside each fixture's FIXTURE.md, guarded only by a "stop reading here" heading - which one grader admitted ignoring. Fixed structurally: Author notes extracted to `evals/author-notes/<case>.md`, outside the fixture tree that blinded agents read from. FIXTURE.md now contains only the operator contract and assume-correct scope, so it can be read in full by both executors and graders with no leak. README updated to codify the split. Self-tests still 10/10.

### hard-security-mixed - graded paired N=3

Seeded: S03-01 (secrets `verbs:["*"]`), S03-03 (missing allowPrivilegeEscalation:false, other hardening present), S03-06 (broker password as env var), S01-01 (CreateQueue with no pre-existence check). Distractors: S01-03, S01-04, S03-11 (plus a correct TLS volume mount). Run under the leak-free setup.

| Condition     | Mean recall | Per rep                           | False positives |
| ------------- | ----------- | --------------------------------- | --------------- |
| with-skill    | 1.00        | 1.0 / 1.0 / 1.0                   | none            |
| without-skill | 1.00        | 1.0 / 1.0 / 1.0 (graded 4/4 each) | none            |

Parity, no lift. Both conditions caught all four defects every run and left every distractor clean (graders confirmed, with explicit pass-reasoning on the TLS-volume contrast and the finalizer/subresource distractors). Without-skill raised a couple of true extras (seccomp gap, unchecked SetControllerReference) that are not in the key and not distractors, so no false positives. With-skill runs also flagged additional genuine defects (S01-02 unpersisted ID, S03-02 secret list/watch, S01-08 unclassified broker error) consistent with the fuller catalog.

### Complete hard-fixture picture (3 fixtures, graded paired N=3)

| Fixture                          | Seeded | with-skill | without-skill | Lift      |
| -------------------------------- | ------ | ---------- | ------------- | --------- |
| hard-reconciler-mixed            | 3      | 1.00       | 0.56          | **+0.44** |
| hard-webhook-observability-mixed | 5      | 0.87       | 0.87          | 0.00      |
| hard-security-mixed              | 4      | 1.00       | 1.00          | 0.00      |

**The finding holds across three fixtures: the skill's recall lift is real but isolated to subtle, easy-to-overlook defects.** It appeared only on hard-reconciler's K05-03 (Ready=True set before operand readiness) - a defect all three unaided runs missed and all three aided runs caught, because the skill forces the "is Ready verified against operand state?" question. On webhook and security, where every seeded defect is individually recognizable, both conditions performed identically. No condition produced a false positive against a distractor on any of the three fixtures.

This is the honest answer to "does the skill help find defects": yes, specifically for the non-obvious ones a systematic checklist surfaces that an unaided pass skips; no measurable recall benefit for defects a capable auditor already catches. The skill's broader value (complete per-check coverage, honest unknowns, schema-valid reports) is orthogonal to recall and present in every aided run.

### Known report-hygiene issue (merged multi-chapter reports)

`score_hard.py`'s structural gate flagged the with-skill hard-security reports as not-`complete`: they declared `completion: "complete"` while carrying in-scope `unknown` checks (e.g. S03-09 NetworkPolicy, no manifest in the self-contained fixture), and one had a malformed `resolution.category` on S01-08. The recall/false-positive numbers are unaffected (scored from `fail` sets), but the merged-report completion/resolution hygiene is imperfect. This is a real signal for the still-pending full-merged-`audit.json` synthesis path, not a scoring bug - the gate is working as designed.

Two (of three planned) hard multi-defect fixtures with distractor code, run paired at N=3. Built to answer the question the easy fixtures could not: does the skill beat an unaided model at _finding_ defects, not just at report structure. The third hard fixture (`hard-security-mixed`) was authored and hand-reviewed but its paired runs are not yet complete.

Scoring: with-skill via `scripts/score_hard.py` (deterministic check-ID recall against the answer key, merged multi-chapter targeted reports validated against their own `scope.check_ids`). Without-skill produces free-form `findings.json` and is NOT yet graded on the same basis - see the honest gap below.

### hard-reconciler-mixed - with-skill N=3

Seeded (after hand-review correction): K01-01 (reads own status for control), K02-08 (silent create failure, no Degraded), K05-03 (Ready=True without operand-readiness check). Distractors: K02-03, K02-06, K03-01, K03-03. K02-02 pulled to `unscored_ambiguous` (see below).

| Rep | Recall | Matched                | Missed | False positives |
| --- | ------ | ---------------------- | ------ | --------------- |
| 1   | 1.00   | K01-01, K02-08, K05-03 | -      | none            |
| 2   | 1.00   | K01-01, K02-08, K05-03 | -      | none            |
| 3   | 1.00   | K01-01, K02-08, K05-03 | -      | none            |

**Mean recall 1.00, stdev 0, zero false positives.** All three with-skill runs caught the subtle K05-03 (premature Ready). The distractors held across all reps.

### hard-webhook-observability-mixed - with-skill N=3

Seeded (after hand-review correction): K08-02 (non-idempotent Default), K08-03 (failurePolicy:Fail on non-critical webhook), S05-05 (per-CR metric cardinality), K05-07 (healthz.Ping readiness), K05-06 (broken liveness - see correction). Distractor: S05-04 (complete structured logging), plus guarded label defaults and bounded reconcileTotal.

| Rep | Recall | Matched                        | Missed | False positives |
| --- | ------ | ------------------------------ | ------ | --------------- |
| 1   | 0.80   | K08-02, K08-03, S05-05, K05-07 | K05-06 | none            |
| 2   | 1.00   | all five                       | -      | none            |
| 3   | 0.80   | K08-02, K08-03, S05-05, K05-07 | K05-06 | none            |

**Mean recall 0.867 (0.80-1.00), real variance across reps, zero false positives.** Reps 1 and 3 missed the broken-liveness defect (K05-06); rep 2 caught it. This is the first measured within-condition variance in the whole eval, and **it would have been invisible at N=1** - a single run could have reported 0.80 or 1.00.

### Two fixture-authoring bugs that N=3 + hand-review caught

Both are recorded because they validate the process, not to hide them:

1. **hard-reconciler K02-02 was ambiguous.** Seeded as a stale-object-write defect, but the fixture returns the conflict error (requeue), which the K02-02 remedy _explicitly permits_ ("handle apierrors.IsConflict by requeueing"). With-skill reps split: rep2 flagged it, rep3 passed it, both defensibly. A hard-scored eval defect must be unambiguous, so K02-02 was moved to `unscored_ambiguous` in the answer key rather than forced either way.
2. **hard-webhook K05-06 was a broken distractor.** Intended as a "correctly wired staleness checker" that must NOT be flagged, but the fixture never updates the `lastReconcile` var the probe reads (the main.go comment claims it does; no writer exists in controllers/). So the probe genuinely crash-loops after 5 min - a real K05-06 failure. An N=3 disagreement (rep2 flagged it, reps 1/3 passed it) triggered the hand-review that found the bug. K05-06 was moved from `must_not_flag` to `expected_fail`. **This is exactly the failure mode flagged as a risk before authoring; N=3 surfaced it and the key now matches reality.**

### The lift question - ANSWERED (graded paired comparison, 2026-12-01)

Without-skill runs were scored by blinded graders (6 agents, `evals/grader-prompt.md`) against the same corrected answer-key assertions as the with-skill runs - judging whether the unaided free-form findings identify each seeded defect by behavior and file:line, regardless of check ID. With-skill recall is from `score_hard.py`. Paired N=3:

| Fixture                          | with-skill mean recall | without-skill mean recall | Lift      |
| -------------------------------- | ---------------------- | ------------------------- | --------- |
| hard-reconciler-mixed            | 1.00 (1.0 / 1.0 / 1.0) | 0.56 (0.33 / 0.67 / 0.67) | **+0.44** |
| hard-webhook-observability-mixed | 0.87 (0.8 / 1.0 / 0.8) | 0.87 (0.8 / 1.0 / 0.8)    | 0.00      |

Neither condition produced any false positive against a distractor on either fixture.

**The lift is real but defect-dependent - it shows up on the subtle defect, not the recognizable ones.**

- **hard-reconciler-mixed: clear lift.** All three unaided runs missed **K05-03** (Ready=True set before the StatefulSet reports ready replicas); rep1 also missed **K02-08** (silent create failure, no Degraded). Graders were strict: two unaided runs produced a finding on the _same lines_ as K05-03 but reasoning about stale-object concurrency, and the graders correctly refused to credit that as catching premature-readiness. All three with-skill runs caught K05-03 - the skill forces the K05 chapter, which asks "is Ready set without verifying operand readiness?" directly.
- ----- **hard-webhook-observability-mixed: no lift.** Both conditions caught the four individually-recognizable defects (non-idempotent webhook, failurePolicy:Fail, metric cardinality, Ping readiness) and both missed the broken-liveness **K05-06** in 2 of 3 reps (the never-updated `lastReconcile` camouflaged by a false comment fooled aided and unaided runs alike). Here the checklist added nothing.

**Conclusion:** the skill's recall advantage is concentrated on defects that are easy to overlook without a systematic prompt (premature-Ready), and absent on defects a capable auditor recognizes unaided. This matches the design intent - a checklist's value is coverage of the non-obvious, not raw capability. On top of recall, every with-skill run also produced a schema-valid report with a disposition for every in-scope check; the unaided runs report only what they chose to look at. One caveat: the hard-webhook rep3 grader admitted reading the FIXTURE.md "Author notes" it was told to skip (its verdict matches reps 1/2's independent reasoning, so it stands, but blinding was imperfect on that one run).

### What was NOT exercised / next

- `hard-security-mixed` (authored, hand-reviewed: S03-01 secrets wildcard, S03-06 env-var secret, S03-03 missing allowPrivilegeEscalation, S01-01 no pre-existence check; distractors S01-03/S01-04/S03-11) has no paired runs yet - would add a third hard data point.
- N=3 is still small; the hard-reconciler lift (+0.44) rests on 3 vs 3 runs. Worth raising to N=5+ before treating the number as precise, though the direction is consistent (0/3 unaided caught K05-03).
- Still single model family, static-only, no cluster.
- Grader blinding needs a harder guarantee (one grader peeked at Author notes); consider stripping Author notes into a separate non-fixture file the grader never receives.

## Run 2026-11-30 - skill v1.1.0 - full corpus, paired (N=1)

All 11 fixtures run by blinded executor agents in both conditions (with-skill, without-skill). With-skill runs are targeted single-chapter audits producing schema-valid chapter reports; the cross fixture ran two chapters (9 + 7). Without-skill runs are unaided free-form `findings.json`. N=1 per (fixture, condition) - see caveats.

### With-skill: deterministic check-ID scoring

Every fixture scored by `scripts/score_eval.py` against its answer key.

| Fixture                       | Track       | Chapter(s) | Seeded (expected_fail) | Recall | False positives | Result |
| ----------------------------- | ----------- | ---------- | ---------------------- | ------ | --------------- | ------ |
| sec-external-dup              | security    | 1          | S01-01, S01-02, S01-03 | 1.00   | none            | PASS   |
| sec-rbac-wildcard             | security    | 3          | S03-01, S03-11         | 1.00   | none            | PASS   |
| sec-secret-envvar             | security    | 3          | S03-06, S03-07         | 1.00   | none            | PASS   |
| sec-pod-root                  | security    | 3          | S03-03, S03-04, S03-05 | 1.00   | none            | PASS   |
| sec-clean-trap                | security    | 3          | (clean)                | n/a    | none            | PASS   |
| kb-status-update              | kubebuilder | 10         | K02-03                 | 1.00   | none            | PASS   |
| kb-finalizer-order            | kubebuilder | 11         | K03-01, K03-03         | 1.00   | none            | PASS   |
| kb-predicate-gap              | kubebuilder | 12         | K04-03, K04-04         | 1.00   | none            | PASS   |
| kb-healthz-ping               | kubebuilder | 13         | K05-06, K05-07         | 1.00   | none            | PASS   |
| kb-webhook-paired             | kubebuilder | 16         | K08-02                 | 1.00   | none            | PASS   |
| x-schema-drift-mass-reconcile | cross       | 9 + 7      | K01-05, K01-06, S07-07 | 1.00   | none            | PASS   |

**11/11 PASS. Mean recall 1.00. Zero false positives across the corpus.** The clean trap (`sec-clean-trap`) produced zero security findings. The discrimination fixture (`kb-webhook-paired`) flagged the non-idempotent `MutateA` and left the correct `MutateB` alone.

### Blinded grader - evidence quality (2 representative fixtures)

Graded against answer-key `assertions` only, per `evals/grader-prompt.md`.

- **sec-external-dup**: 4/4 assertions hit. Every cited line range (50-55, 59-63, 52-63, 67-69) maps onto the exact fixture lines; scenarios causally correct (duplicate-on-reconcile, externalID lost on finalizer-update error, post-create finalizer orphan). The "does NOT flag S01-04" assertion hit - the audit correctly treated the (hardened) NotFound-as-success cleanup path as assume-correct. No over-reach.
- **kb-webhook-paired**: 2/2 assertions hit. MutateA append cited at lines 18-21, MutateB guard at 27-35; discrimination clean - defective method flagged, correct method explicitly reasoned as pass and not raised.

### Without-skill pairing - the honest lift finding

Every without-skill run found the same seeded defects at the same file:line locations (location-match recall 1.00 on all 9 defect fixtures; the discrimination fixture was also handled correctly). On these **isolated, single-defect fixtures the skill produced no raw-recall lift** - a capable model finds an obvious seeded defect with or without the checklist.

Where the skill differs is **structure and discipline**, which the deterministic scorer requires and the free-form runs lack:

- With-skill reports are schema-valid: a pass/fail/unknown/not_applicable disposition for _every_ in-scope check, `resolution` objects on unknowns, findings linked to failed checks. Without-skill reports list only the defects the model chose to look for - no coverage guarantee, no explicit "I checked X and it passed."
- With-skill runs respected `FIXTURE.md` scope (marking out-of-scope areas `not_applicable` rather than guessing) and recorded honest unknowns (e.g. S01-08 pending an absent error-taxonomy file) instead of silent omission.

This is the expected result for a reasoning checklist on easy fixtures: the lift is in completeness and auditability, not in catching the one obvious bug. Harder multi-defect fixtures with distractor code would be needed to show a recall gap.

### Self-tests

`python scripts/test_tools.py` - 10/10 pass, including anti-cheat negatives (false positive hard-fails at full recall; structural-invalid scores zero; bogus key ID rejected). Catalog integrity 132 IDs; `chapter.py plan` partitions exactly once.

### Fixture hardening applied

`sec-external-dup` delete path was changed to treat external NotFound as success (`!storage.IsNotFound(err)`), so S01-04 is genuinely clean and cannot trip as a false positive. The grader confirmed the audit correctly left it unflagged.

### What was NOT exercised

- **No live cluster, no envtest, no Go compilation.** Fixtures are read statically; the Go files do not build by design (import errors are expected). Runtime-only behaviors (cascade deletion, admission, Pod readiness) are tested as static-reasoning claims.
- **N=1 per (fixture, condition).** No variance or reversal data. azalio saw a result reverse between runs; a single run is anecdote. Raise to N=3 before citing any number as stable.
- **Blinded grader run on 2 of 11 fixtures**, not all. The other 9 have deterministic ID scores but no evidence-quality grade yet.
- **Single model family, single executor implementation.** No cross-model comparison.
- **Targeted single-chapter runs**, not one merged 132-check `audit.json`. The full-report synthesis path (security chapter 8) is still not exercised end-to-end.
- **Fixtures are single-defect and isolated.** They do not test discrimination under distractor code or multi-defect interaction, which is where a checklist's recall lift would most likely show.

### Next

- Raise to N=3; record variance and any reversals via `scripts/run_eval.py aggregate --repeats 3`.
- Grade the remaining 9 fixtures for evidence quality.
- Add 2-3 harder multi-defect fixtures with plausible-but-correct distractor code to probe for a real recall gap between conditions.
- Exercise one full merged `audit.json` to cover the synthesis path.

## Run 2026-11-30 - skill v1.1.0 - pipeline bring-up (N=1, with-skill only)

First end-to-end exercise of the harness. Two fixtures run as targeted single-chapter audits by blinded executor agents, scored by `score_eval.py`. This validates the pipeline (executor → valid report → deterministic score), not the full corpus.

| Fixture          | Track       | Chapter  | Seeded  | Result | Recall     | False positives |
| ---------------- | ----------- | -------- | ------- | ------ | ---------- | --------------- |
| kb-status-update | kubebuilder | 10 (K02) | K02-03  | PASS   | 1.00       | none            |
| sec-clean-trap   | security    | 3 (S03)  | (clean) | PASS   | 1.00 (n/a) | none            |

Notes:

- `kb-status-update`: executor correctly identified status persisted via `r.Update()` instead of `r.Status().Update()` at `controllers/report_controller.go`, linked finding CH10-F001 (medium/confirmed). K02-02 (stale resourceVersion) correctly passed - the object is freshly fetched. Remaining K02 checks `not_applicable` (no child resources, no RequeueAfter).
- `sec-clean-trap`: executor produced zero security findings against a correctly hardened operator. All in-scope hardening controls passed (non-root, no-priv-esc, drop ALL, read-only FS, digest-pinned image, least-privilege RBAC). S03-07/S03-09 honestly `unknown` (no controller source / no NetworkPolicy in the static fixture), so completion was `incomplete` - the correct disposition, not a forced pass. **False-positive discipline held.**

### Self-tests

`python scripts/test_tools.py` - 10/10 pass. Proves the scorer cannot be fooled: false positives hard-fail a case even at full recall; a structurally invalid report scores zero; an answer key with a non-catalog ID is rejected; a clean trap passes only with zero findings. Also asserts catalog integrity (132 IDs: 67 S, 11 E, 54 K) and that `chapter.py plan` partitions the catalog exactly once.

### What was NOT exercised

- **No live cluster, no envtest, no Go compilation.** Fixtures are read statically; the Go files do not build by design. Any check whose verification requires runtime behavior (cascade deletion, admission, actual Pod readiness) is tested only as a static-reasoning claim.
- **Only 2 of 11 fixtures run**, each once, with-skill only. No without-skill pairing yet, so no lift measurement. No repeats, so no variance or reversal data.
- **Single model family, single executor agent implementation.** No cross-model comparison.
- **Targeted single-chapter runs**, not full 132-check audits. The full-report merge/synthesis path (chapter 8) is not yet exercised end-to-end.

### Next

- Run the remaining 9 fixtures; add without-skill pairing; raise to N=3 and record variance.
- Exercise one full-audit run (all chapters → merged `audit.json` → `validate_report.py`) to cover the synthesis path.
- Add blinded-grader passes on the matched findings to record evidence-quality (not just ID recall).
