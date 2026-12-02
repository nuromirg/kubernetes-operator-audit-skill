# kubernetes-operator-audit-skill

A Kubernetes operator security and production-readiness audit skill for Claude Code, Codex, and opencode. The checks are split into two tracks.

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

The skill is plain files: a `SKILL.md`, a `references/` directory, and stdlib-only Python scripts in `scripts/`. Installing means copying those into a skills directory the agent reads.

> One install covers Claude Code, Codex, and opencode. All three read the same skill-directory format. Claude Code reads `~/.claude/skills/`, Codex reads `~/.agents/skills/`, and opencode reads both. Installing to the Claude and Codex paths makes the skill available in all three, which is what the default install does.

### Option 1 - git clone into the skills dir

Clone straight into the directory the agent reads. The clone's folder name must be `kubernetes-operator-audit-skill` so the agent resolves the skill by that name.

```sh
# Claude Code (and opencode):
mkdir -p ~/.claude/skills
git clone https://github.com/nuromirg/kubernetes-operator-audit-skill.git \
  ~/.claude/skills/kubernetes-operator-audit-skill

# Codex (and opencode):
mkdir -p ~/.agents/skills
git clone https://github.com/nuromirg/kubernetes-operator-audit-skill.git \
  ~/.agents/skills/kubernetes-operator-audit-skill
```

Update later with `git -C ~/.claude/skills/kubernetes-operator-audit-skill pull`.

### Option 2 - npx (no clone)

```sh
# Default: ~/.claude/skills/ + ~/.agents/skills/ - Claude Code, Codex, and opencode
npx kubernetes-operator-audit-skill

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

Ships runtime files only (no eval fixtures).

### Verify the install

```sh
cd ~/.claude/skills/kubernetes-operator-audit-skill   # or ~/.agents/skills/...
python3 scripts/validate_report.py --list-checks | head -1
```

Claude Code and Codex then show the skill to the agent as `kubernetes-operator-audit-skill`. opencode reads it from either directory.

## Paths reference

| Tool                        | Global                                                   | Project-local                |
| --------------------------- | -------------------------------------------------------- | ---------------------------- |
| Claude Code                 | `~/.claude/skills/<name>/`                               | `./.claude/skills/<name>/`   |
| Codex                       | `~/.agents/skills/<name>/`                               | `./.agents/skills/<name>/`   |
| opencode (reads both roots) | `~/.claude/skills/<name>/` or `~/.agents/skills/<name>/` | same, project-local          |
| opencode (native, optional) | `~/.config/opencode/skills/<name>/`                      | `./.opencode/skills/<name>/` |

## Working from a local copy

If you have cloned the repo somewhere and want to install from that checkout (or you are a contributor who also wants the eval harness), use Task or a manual copy.

```sh
git clone https://github.com/nuromirg/kubernetes-operator-audit-skill.git
cd kubernetes-operator-audit-skill

# Task (requires go-task + Python): installs to both roots, covers all three tools
task install            # -> ~/.claude/skills/ and ~/.agents/skills/
task install:dry-run    # preview
task uninstall          # remove from both

# Or copy by hand:
cp -R SKILL.md references scripts ~/.claude/skills/kubernetes-operator-audit-skill/
cp -R SKILL.md references scripts ~/.agents/skills/kubernetes-operator-audit-skill/
```

## Using the skill

Point the agent at an operator repository and ask for an audit. The skill:

1. Inventories the repo (`scripts/inventory.py`, read-only).
2. Runs `scripts/chapter.py plan` to assign all checks to 16 chapters.
3. Audits each chapter in isolation (`chapter.py context N`), saving a partial report.
4. Merges into a final `audit.json` validated by `scripts/validate_report.py`, plus a human `audit.md`.

See `SKILL.md` and `references/chapter-workflow.md` for the full workflow.

### Scoping the audit

By default the skill runs all checks. To run only part of it, copy one of these prompts when you invoke the skill. The agent reads the chapter map from `scripts/chapter.py plan` and audits only what you name; the final report still records every catalog ID, marking the skipped ones out of scope.

Whole track:

| Prompt                      | Covers        | Checks                      |
| --------------------------- | ------------- | --------------------------- |
| audit the kubebuilder track | chapters 1-8  | `K01`-`K08`                 |
| audit the security track    | chapters 9-16 | `S01`-`S08`, `E-01`..`E-11` |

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

You can also combine them, for example "audit finalizers and RBAC hardening".

## Development

```sh
task            # list tasks
task ci         # catalog integrity + self-tests (the CI gate)
task test       # self-test suite only
task lint       # byte-compile all scripts
```

CI runs `task lint` and `task ci`, and parse-checks the npx installer. The eval that measures how well the skill finds seeded defects runs separately; see `evals/README.md` and `evals/validation-results.md`.

## License

MIT
