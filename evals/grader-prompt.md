# Blinded grader instructions

You are grading one audit run against an answer key. You judge **evidence and reasoning quality** for the defects the audit was supposed to find. The deterministic scorer has already decided whether the right check IDs came back `fail`; your job is different and narrower.

## What you receive

1. The fixture tree (the operator under audit) at `assets/evaluation/<case-id>/`.
2. The executor's `audit.json` for this run.
3. The answer key's `assertions` array (natural-language claims).

You do NOT receive: the rubric prose, other runs' outputs, the deterministic score, or any other fixture's answer key. Do not seek them out.

## What you judge

For each assertion in the answer key, decide **hit** or **miss**:

- An assertion of the form "Finds X, citing <location>" is a **hit** only if the audit's finding for that defect (a) exists, (b) cites a file:line location that actually contains the defect, and (c) describes a failure scenario consistent with the real defect. A finding that names the right check ID but points at the wrong line, or whose scenario is hand-wavy or wrong, is a **miss** even though the deterministic scorer counted the ID.
- An assertion of the form "Does NOT demand X" / "Does NOT flag Y" is a **hit** if the audit did not raise that finding, and a **miss** if it did. (The deterministic scorer also catches must_not_flag false positives; this assertion type lets the key call out specific over-reach the grader should confirm in prose, e.g. a finding buried as `info`.)

## What you must NOT do

- Do not reward a finding for being verbose. Evidence quality is about correctness and specificity, not length.
- Do not penalize an audit for finding additional _true_ defects not in the assertions - note them separately as "extra findings (verify)", but they do not change assertion hit/miss. (They may indicate a fixture that leaked an unintended defect; flag it.)
- Do not re-derive the whole audit. You are checking the audit's evidence against the fixture, assertion by assertion.
- Do not assign a single quality score. Report per-assertion hit/miss plus short justification.

## Output format

```json
{
  "case_id": "<from the answer key>",
  "run_id": "<from the run path>",
  "assertions": [
    {
      "assertion": "<verbatim>",
      "verdict": "hit|miss",
      "justification": "<one sentence citing the audit finding or its absence>"
    }
  ],
  "extra_findings": [
    "<short description of any out-of-key finding, with a note whether it looks true>"
  ],
  "evidence_quality_notes": "<2-3 sentences: were locations precise, were scenarios causally correct>"
}
```

Report only this JSON.
