# kubernetes-operator-audit-skill

Three Kubernetes operator audit skills for Claude Code, Codex, and opencode.

| Skill | Scope | Checks |
| --- | --- | --- |
| [`operator-design-audit`](skills/operator-design-audit/SKILL.md) | API design and implementation correctness | 54 `K*` checks |
| [`operator-security-audit`](skills/operator-security-audit/SKILL.md) | Security and production reliability | 78 `S*`/`E-*` checks |
| [`operator-all-in-one-audit`](skills/operator-all-in-one-audit/SKILL.md) | Both workflows with one reconciled report | All 132 checks |

Each skill installs independently with its own references and runtime tools. All-in-one bundles both workflows. The [split plan](docs/skill-split-plan.md) records ownership, packaging, and migration decisions.

Kubebuilder track, the API and reconciler correctness core, from the [Kubebuilder book](https://book.kubebuilder.io/) and the [Operator Framework Book](https://www.oreilly.com/library/view/the-kubernetes-operator/9781803232850/):

| Checks | What it audits | Reference |
| --- | --- | --- |
| `K01` | API design and CRD schema | [`references/kb/ch01.md`](references/kb/ch01.md) |
| `K02` | Reconciler implementation correctness | [`references/kb/ch02.md`](references/kb/ch02.md) |
| `K03` | Finalizers and ownership lifecycle | [`references/kb/ch03.md`](references/kb/ch03.md) |
| `K04` | Watches, predicates, and event completeness | [`references/kb/ch04.md`](references/kb/ch04.md) |
| `K05` | Status conditions, metrics, and health probes | [`references/kb/ch05.md`](references/kb/ch05.md) |
| `K06` | Testing correctness and envtest limitations | [`references/kb/ch06.md`](references/kb/ch06.md) |
| `K07` | OLM packaging and distribution | [`references/kb/ch07.md`](references/kb/ch07.md) |
| `K08` | Webhooks, conversion, and multi-version APIs | [`references/kb/ch08.md`](references/kb/ch08.md) |

Security track, from the [NSA/CISA Kubernetes Hardening Guidance](https://media.defense.gov/2022/Aug/29/2003066362/-1/-1/0/CTR_KUBERNETES_HARDENING_GUIDANCE_1.2_20220829.PDF), the [CNCF Cloud Native Security Whitepaper](https://www.cncf.io/wp-content/uploads/2022/09/CNCF_cloud-native-security-whitepaper-Sep2022.pdf) and [Supply Chain Security Paper](https://github.com/cncf/tag-security/blob/main/community/working-groups/supply-chain-security/supply-chain-security-paper/), [SLSA](https://slsa.dev/spec/v1.0/), and the [OpenTelemetry semantic conventions](https://opentelemetry.io/docs/specs/semconv/):

| Checks | What it audits | Reference |
| --- | --- | --- |
| `S01`, `E-01`..`E-03` | External resource lifecycle and idempotency | [`references/ch01.md`](references/ch01.md) |
| `S02`, `E-04` | Production blast radius | [`references/ch02.md`](references/ch02.md) |
| `S03`, `E-05`, `E-06` | Workload hardening and least privilege | [`references/ch03.md`](references/ch03.md) |
| `S04`, `E-07` | Supply chain integrity | [`references/ch04.md`](references/ch04.md) |
| `S05`, `E-08`, `E-09` | Observability | [`references/ch05.md`](references/ch05.md) |
| `S06`, `E-10` | Multi-tenancy isolation | [`references/ch06.md`](references/ch06.md) |
| `S07`, `E-11` | Upgrade safety and migration | [`references/ch07.md`](references/ch07.md) |
| `S08` | Cross-cutting synthesis | [`references/ch08.md`](references/ch08.md) |

Per-check citations are in [`references/sources.md`](references/sources.md).

The audit works through one chapter per fresh context and merges the results into a single report (`audit.json` and `audit.md`). Every finding carries a `file:line` location and a failure scenario.

## Install

> [!TIP]
> Install all three skills for Claude Code, Codex, and opencode.
>
> ```bash
> curl -fsSL https://raw.githubusercontent.com/nuromirg/kubernetes-operator-audit-skill/main/bin/install.sh | bash
> ```

Each installation contains a `SKILL.md`, `references/`, and stdlib-only Python scripts in `scripts/`. The Bash installer assembles these with standard shell tools. Remote installation requires `curl` and `tar`. Python 3.9+ runs the audit tools. The optional npm installation requires Node.js 18+.

> One install covers Claude Code, Codex, and opencode. All three read the same skill-directory format. Claude Code reads `~/.claude/skills/`, Codex reads `~/.agents/skills/`, and opencode reads both. Installing to the Claude and Codex paths makes the skill available in all three, which is what the default install does.

### Customize the Bash installation

Install one skill for Codex and opencode.

```sh
curl -fsSL https://raw.githubusercontent.com/nuromirg/kubernetes-operator-audit-skill/main/bin/install.sh | bash -s -- --codex --skill operator-design-audit
```

The installer downloads the repository archive into a temporary directory, assembles the selected skills, and removes the temporary files. Repeat `--skill` to select several. Use `--claude`, `--project`, or `--dry-run` as needed.

### Alternative installation with npx

```sh
# Default: ~/.claude/skills/ + ~/.agents/skills/ - Claude Code, Codex, and opencode
npx kubernetes-operator-audit-skill

# Select one skill (repeat --skill to select several):
npx kubernetes-operator-audit-skill --skill operator-design-audit
npx kubernetes-operator-audit-skill --skill operator-security-audit
npx kubernetes-operator-audit-skill --skill operator-all-in-one-audit

# One tool only:
npx kubernetes-operator-audit-skill --claude    # Claude path only
npx kubernetes-operator-audit-skill --codex     # Codex path only

# Repo-local (./.claude + ./.agents) instead of $HOME:
npx kubernetes-operator-audit-skill --project

# Also opencode's native dir (only if you disabled its .claude/.agents compatibility):
npx kubernetes-operator-audit-skill --opencode

# Preview without writing:
npx kubernetes-operator-audit-skill --dry-run
```

Installed skills contain runtime files only. The npm package retains its existing package and command name. These commands install the split skills once this checkout is published.

### Verify the install

```sh
cd ~/.agents/skills/operator-design-audit
python3 scripts/validate_report.py --list-checks
python3 scripts/chapter.py plan
```

Expect 54 checks for design, 78 for security, and 132 for all-in-one. Agents discover the skills by their directory names. Design and security support automatic selection for audit requests. All-in-one preserves explicit invocation.

Existing installations named `kubernetes-operator-audit-skill` remain available until removed. The root `SKILL.md` retains compatibility for workflows that read the checkout directly.

## Paths reference

| Tool                        | Global                                                   | Project-local                |
| --------------------------- | -------------------------------------------------------- | ---------------------------- |
| Claude Code                 | `~/.claude/skills/<name>/`                               | `./.claude/skills/<name>/`   |
| Codex                       | `~/.agents/skills/<name>/`                               | `./.agents/skills/<name>/`   |
| opencode (reads both roots) | `~/.claude/skills/<name>/` or `~/.agents/skills/<name>/` | same, project-local          |
| opencode (native, optional) | `~/.config/opencode/skills/<name>/`                      | `./.opencode/skills/<name>/` |

## Working from a local copy

Contributors can use Task to install the three skills from the checkout. Task and the npm command use the same shell installer.

```sh
git clone https://github.com/nuromirg/kubernetes-operator-audit-skill.git
cd kubernetes-operator-audit-skill

# Task (requires go-task + Python): installs to both roots, covers all three tools
task install            # -> ~/.claude/skills/ and ~/.agents/skills/
task install:dry-run    # preview
task uninstall          # remove from both

```

## Using the skill

Point the agent at an operator repository and invoke the desired skill. For example, ask it to use `operator-design-audit` to review an operator's reconciliation and API design, `operator-security-audit` for security and production readiness, or `operator-all-in-one-audit` for both. Each workflow:

1. Inventories the repo (`scripts/inventory.py`, read-only).
2. Runs `scripts/chapter.py plan --track design`, `--track security`, or `--track all` to assign its checks.
3. Audits each chapter in isolation (`chapter.py context N`), saving a partial report.
4. Merges into `audit.json` validated against its own catalog, plus a human `audit.md`.

See `SKILL.md` and `references/chapter-workflow.md` for the full workflow.

### Scoping the audit

By default each skill runs its own complete catalog. To run a subset, name the desired areas. The final report retains every ID from that skill's catalog and marks excluded checks out of scope. Chapter artifacts contain only assigned IDs. In the source checkout, select the final validator's catalog with `--track`.

```sh
python3 scripts/chapter.py plan --track design
python3 scripts/validate_report.py --track design audit.json
```

Whole track:

| Prompt                      | Covers        | Checks                      |
| --------------------------- | ------------- | --------------------------- |
| use operator-design-audit | chapters 1-8  | `K01`-`K08`                 |
| use operator-security-audit | chapters 9-16 | `S01`-`S08`, `E-01`..`E-11` |

Single area (kubebuilder):

| Prompt                                       | Checks |
| -------------------------------------------- | ------ |
| audit the CRD and API design                 | `K01`  |
| audit the reconciler implementation          | `K02`  |
| audit finalizers and ownership               | `K03`  |
| audit watches and event predicates           | `K04`  |
| audit status conditions, metrics, and probes | `K05`  |
| audit the tests                              | `K06`  |
| audit the OLM packaging                      | `K07`  |
| audit the webhooks                           | `K08`  |

Single area (security):

| Prompt                                            | Checks                |
| ------------------------------------------------- | --------------------- |
| audit external resource lifecycle and idempotency | `S01`, `E-01`..`E-03` |
| audit production blast radius                     | `S02`, `E-04`         |
| audit workload hardening and RBAC                 | `S03`, `E-05`, `E-06` |
| audit supply chain integrity                      | `S04`, `E-07`         |
| audit observability                               | `S05`, `E-08`, `E-09` |
| audit multi-tenancy isolation                     | `S06`, `E-10`         |
| audit upgrade safety                              | `S07`, `E-11`         |

Use `operator-all-in-one-audit` for a mixed request such as "audit finalizers and RBAC hardening".

## Development

```sh
task            # list tasks
task ci         # catalog integrity + self-tests (the CI gate)
task test       # self-test suite only
task lint       # byte-compile all scripts
```

CI runs `task lint`, `task ci`, and the deterministic eval harness. Installation tests exercise standalone bundles, Markdown links, chapter contexts, and full/targeted report validation. CI also checks npm package contents. The eval that measures defect detection runs separately. Historical results describe the earlier combined skill. See `evals/README.md` and `evals/validation-results.md`.

## License

MIT
