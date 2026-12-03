# Operator audit skill split

## Scope

Create three independently installable skills with the agreed names. Retain existing checks and failure criteria while changing invocation, packaging, and report coverage.

| Skill | Owned checks | Chapters | Report |
| --- | --- | --- | --- |
| `operator-design-audit` | 54 `K*` controls | 1-8 | Complete design report |
| `operator-security-audit` | 67 `S*` and 11 `E-*` controls | 9-16 | Complete security and reliability report |
| `operator-all-in-one-audit` | Union of both catalogs, 132 controls | 1-16 | One reconciled combined report |

Security retains external lifecycle, scale, observability, and upgrade checks. Its description explicitly includes production reliability. Chapter 16 remains a security evidence pass because its eight `S08-*` controls belong to that catalog. The all-in-one coordinator owns cross-track reconciliation and final reporting.

## Implementation

1. Put authored entry points under `skills/<name>/SKILL.md`. Keep common workflows, report schema, provenance, and Python tools in their canonical locations.
2. Add track selection to chapter planning and report validation. Each standalone installation contains its own rules and validates its own complete catalog. Keep global chapter numbers and check IDs stable for committed artifacts.
3. Assemble self-contained installations from canonical sources. Copy common runtime files into each installation and bundle both authored workflows with all-in-one. Rewrite source-relative Markdown links during assembly.
4. Document one-line Bash installation via `curl`. Streamed execution downloads and extracts a repository archive into a temporary directory. Local checkout, Task, and npm installation use the same script. Update the package file list, README, and future evaluation packets. Retain the repository-root entry point for existing checkout-based callers.
5. Verify temporary installations, catalog partitioning, chapter contexts, full and targeted report validation, Markdown links, and npm package contents. Run existing CI and the deterministic evaluation harness.

## Invocation and migration

Design and security use automatic discovery so an agent can select them for a requested audit. All-in-one preserves the previous combined skill's explicit invocation policy.

The existing npm package and command install the new skills. Default installation includes all three. `--skill <name>` selects one. Existing legacy installations remain available until the user removes them. The root `SKILL.md` routes older checkout workflows to all-in-one.

Standalone reports use `scope.mode: "full"` relative to their own catalog. A combined full report covers 132 checks. A subset uses targeted scope. A chapter artifact contains only its assigned checks. Historical artifacts retain their current contract.
