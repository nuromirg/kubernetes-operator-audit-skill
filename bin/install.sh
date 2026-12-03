#!/usr/bin/env bash
set -eu

audit_all_skills='operator-design-audit operator-security-audit operator-all-in-one-audit'
audit_skills=''
audit_project=no
audit_claude=no
audit_codex=no
audit_opencode=no
audit_dry_run=no
audit_stage=''
audit_pending=''
audit_download=''

usage() {
  cat <<'EOF'
Install operator audit skills for Claude Code, Codex, and opencode.

Usage: bash install.sh [--skill NAME] [--claude|--codex] [--opencode] [--project] [--dry-run]
       curl -fsSL https://raw.githubusercontent.com/nuromirg/kubernetes-operator-audit-skill/main/bin/install.sh | bash -s -- [options]
  --skill NAME Install one skill. Repeat to select several. Default installs all three.
  Names: operator-design-audit, operator-security-audit, operator-all-in-one-audit
  --claude     Claude path only (~/.claude/skills)
  --codex      Codex path only (~/.agents/skills)
  --opencode   Also opencode's native skills directory
  --project    Use project-local skills directories
  --dry-run    Preview without writing

Default destinations are ~/.claude/skills and ~/.agents/skills. opencode reads both.
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --project|-p) audit_project=yes ;;
    --claude) audit_claude=yes ;;
    --codex) audit_codex=yes ;;
    --opencode) audit_opencode=yes ;;
    --dry-run|-n) audit_dry_run=yes ;;
    --help|-h) usage; exit 0 ;;
    --skill)
      if [ "$#" -lt 2 ]; then
        printf '%s\n' '--skill requires a skill name' >&2
        exit 1
      fi
      case "$2" in
        operator-design-audit|operator-security-audit|operator-all-in-one-audit) ;;
        *) printf 'unknown skill: %s\n' "$2" >&2; exit 1 ;;
      esac
      case " $audit_skills " in
        *" $2 "*) ;;
        *) audit_skills="$audit_skills $2" ;;
      esac
      shift
      ;;
    *) printf 'unknown argument: %s\n' "$1" >&2; exit 1 ;;
  esac
  shift
done

if [ -z "$audit_skills" ]; then audit_skills=$audit_all_skills; fi

cleanup() {
  if [ -n "$audit_pending" ]; then rm -rf "$audit_pending"; fi
  if [ -n "$audit_stage" ]; then rm -rf "$audit_stage"; fi
  if [ -n "$audit_download" ]; then rm -rf "$audit_download"; fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

audit_script=${BASH_SOURCE[0]:-}
if [ -n "$audit_script" ]; then
  AUDIT_SOURCE_ROOT=$(CDPATH= cd -P "$(dirname "$audit_script")/.." && pwd)
else
  audit_download=$(mktemp -d "${TMPDIR:-/tmp}/operator-audit-download.XXXXXX")
  audit_archive_url=${OPERATOR_AUDIT_ARCHIVE_URL:-https://codeload.github.com/nuromirg/kubernetes-operator-audit-skill/tar.gz/refs/heads/main}
  printf '%s\n' 'Downloading operator audit skills...'
  curl -fsSL "$audit_archive_url" -o "$audit_download/source.tar.gz"
  mkdir "$audit_download/source"
  tar -xzf "$audit_download/source.tar.gz" -C "$audit_download/source" --strip-components=1
  AUDIT_SOURCE_ROOT=$audit_download/source
fi

copy_file() (
  audit_source=$AUDIT_SOURCE_ROOT/$1
  audit_target=$2
  audit_mode=$3
  if [ ! -f "$audit_source" ]; then
    printf 'missing source file: %s\n' "$audit_source" >&2
    exit 1
  fi
  if [ "$audit_dry_run" = yes ]; then
    printf '  + %s -> %s\n' "$1" "$audit_target"
    exit 0
  fi
  mkdir -p "$(dirname "$audit_target")"
  case "$audit_mode" in
    entry)
      sed -e 's|\.\./\.\./references/|references/|g' \
          -e 's|\.\./operator-design-audit/SKILL\.md|references/design-audit.md|g' \
          -e 's|\.\./operator-security-audit/SKILL\.md|references/security-audit.md|g' \
          "$audit_source" > "$audit_target"
      ;;
    workflow) sed 's|\.\./\.\./references/||g' "$audit_source" > "$audit_target" ;;
    copy) cp "$audit_source" "$audit_target" ;;
  esac
)

assemble_skill() (
  audit_name=$1
  audit_bundle=$2/$audit_name
  copy_file "skills/$audit_name/SKILL.md" "$audit_bundle/SKILL.md" entry
  for audit_ref in chapter-workflow.md report-format.md sources.md; do
    copy_file "references/$audit_ref" "$audit_bundle/references/$audit_ref" copy
  done
  for audit_script in inventory.py chapter.py validate_report.py; do
    copy_file "scripts/$audit_script" "$audit_bundle/scripts/$audit_script" copy
  done
  case "$audit_name" in
    operator-design-audit) audit_tracks=design ;;
    operator-security-audit) audit_tracks=security ;;
    operator-all-in-one-audit) audit_tracks='design security' ;;
  esac
  for audit_track in $audit_tracks; do
    for audit_n in 01 02 03 04 05 06 07 08; do
      audit_ref=references/ch$audit_n.md
      if [ "$audit_track" = design ]; then audit_ref=references/kb/ch$audit_n.md; fi
      copy_file "$audit_ref" "$audit_bundle/$audit_ref" copy
    done
    if [ "$audit_track" = security ]; then
      copy_file references/extended-checks.md "$audit_bundle/references/extended-checks.md" copy
    fi
  done
  if [ "$audit_name" = operator-all-in-one-audit ]; then
    for audit_track in design security; do
      copy_file "skills/operator-$audit_track-audit/SKILL.md" "$audit_bundle/references/$audit_track-audit.md" workflow
    done
  fi
)

install_root() {
  for audit_name in $audit_skills; do
    audit_target=$1/$audit_name
    printf '\n%s\n' "$audit_target"
    if [ "$audit_dry_run" = yes ]; then
      assemble_skill "$audit_name" "$1"
    else
      mkdir -p "$1"
      audit_pending=$(mktemp -d "$1/.$audit_name.XXXXXX")
      cp -R "$audit_stage/$audit_name/." "$audit_pending/"
      rm -rf "$audit_target"
      mv "$audit_pending" "$audit_target"
      audit_pending=''
      printf '  installed %s\n' "$audit_name"
    fi
  done
}

# Assemble every selected skill before replacing any existing installation.
if [ "$audit_dry_run" = no ]; then
  audit_stage=$(mktemp -d "${TMPDIR:-/tmp}/operator-audit.XXXXXX")
  for audit_name in $audit_skills; do assemble_skill "$audit_name" "$audit_stage"; done
fi

if [ "$audit_project" = yes ]; then audit_root=$PWD; else audit_root=$HOME; fi
if [ "$audit_claude" = yes ] || [ "$audit_codex" = no ]; then install_root "$audit_root/.claude/skills"; fi
if [ "$audit_codex" = yes ] || [ "$audit_claude" = no ]; then install_root "$audit_root/.agents/skills"; fi
if [ "$audit_opencode" = yes ]; then
  if [ "$audit_project" = yes ]; then
    install_root "$audit_root/.opencode/skills"
  else
    install_root "$audit_root/.config/opencode/skills"
  fi
fi
