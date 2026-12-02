#!/usr/bin/env node
'use strict';

// Installer for the kubernetes-operator-audit-skill.
// Copies the runtime skill (SKILL.md + references/ + scripts/) into a skills directory.
//
// The skill directory format is shared across Claude Code, Codex, and opencode:
//   - Claude Code reads  ~/.claude/skills/<name>/  (and ./.claude/skills/)
//   - Codex reads        ~/.agents/skills/<name>/  (and ./.agents/skills/)
//   - opencode reads both the .claude and .agents roots directly
// So installing to the Claude AND Codex paths covers all three tools. That is the
// default. Flags narrow or extend the set.
//
//   npx kubernetes-operator-audit-skill             # ~/.claude/skills + ~/.agents/skills (all three tools)
//   npx kubernetes-operator-audit-skill --claude    # Claude path only
//   npx kubernetes-operator-audit-skill --codex     # Codex path only
//   npx kubernetes-operator-audit-skill --opencode  # also opencode's native ~/.config/opencode/skills
//   npx kubernetes-operator-audit-skill --project   # repo-local (./.claude + ./.agents) instead of $HOME
//   npx kubernetes-operator-audit-skill --dry-run   # show what would be copied
//
// Runtime files only - eval fixtures/answer-keys are not shipped in the npm package.

const fs = require('fs');
const path = require('path');
const os = require('os');

const SKILL_NAME = 'kubernetes-operator-audit-skill';
const SRC_ROOT = path.resolve(__dirname, '..');
const RUNTIME = ['SKILL.md', 'references', 'scripts'];

function parseArgs(argv) {
  const args = { project: false, claude: false, codex: false, opencode: false, dryRun: false, help: false };
  for (const a of argv) {
    if (a === '--dry-run' || a === '-n') args.dryRun = true;
    else if (a === '--project' || a === '-p') args.project = true;
    else if (a === '--claude') args.claude = true;
    else if (a === '--codex') args.codex = true;
    else if (a === '--opencode') args.opencode = true;
    else if (a === '--help' || a === '-h') args.help = true;
    else { console.error(`unknown argument: ${a}`); args.help = true; }
  }
  return args;
}

// Resolve install destinations. Default (no tool flag) = Claude + Codex paths,
// which together cover Claude Code, Codex, and opencode. A tool flag restricts to
// the named set; --opencode adds opencode's native dir on top.
function destinations(args) {
  const home = os.homedir();
  const root = args.project ? process.cwd() : home;
  const named = args.claude || args.codex;
  const scope = args.project ? 'project' : 'global';
  const dests = [];
  if (!named || args.claude) {
    dests.push({
      label: `Claude Code / opencode (${scope})`,
      dir: path.join(args.project ? root : home, '.claude', 'skills', SKILL_NAME),
    });
  }
  if (!named || args.codex) {
    dests.push({
      label: `Codex / opencode (${scope})`,
      dir: path.join(args.project ? root : home, '.agents', 'skills', SKILL_NAME),
    });
  }
  if (args.opencode) {
    dests.push({
      label: `opencode native (${scope})`,
      dir: args.project
        ? path.join(root, '.opencode', 'skills', SKILL_NAME)
        : path.join(home, '.config', 'opencode', 'skills', SKILL_NAME),
    });
  }
  return dests;
}

function copyRecursive(src, dest, dryRun) {
  const stat = fs.statSync(src);
  if (stat.isDirectory()) {
    if (path.basename(src) === '__pycache__') return;
    if (!dryRun) fs.mkdirSync(dest, { recursive: true });
    for (const entry of fs.readdirSync(src)) {
      copyRecursive(path.join(src, entry), path.join(dest, entry), dryRun);
    }
  } else {
    if (src.endsWith('.pyc')) return;
    if (dryRun) console.log(`  + ${path.relative(SRC_ROOT, src)}`);
    else {
      fs.mkdirSync(path.dirname(dest), { recursive: true });
      fs.copyFileSync(src, dest);
    }
  }
}

function installTo(dest, dryRun) {
  console.log(`\n${dest.label}: ${dest.dir}${dryRun ? '  (dry-run)' : ''}`);
  if (!dryRun && fs.existsSync(dest.dir)) fs.rmSync(dest.dir, { recursive: true, force: true });
  for (const item of RUNTIME) {
    const src = path.join(SRC_ROOT, item);
    if (!fs.existsSync(src)) { console.error(`  ! missing source: ${item} - aborting`); process.exit(1); }
    copyRecursive(src, path.join(dest.dir, item), dryRun);
  }
  if (!dryRun) console.log(`  installed ${SKILL_NAME}`);
}

function main() {
  const args = parseArgs(process.argv.slice(2));
  if (args.help) {
    console.log(
      `Install ${SKILL_NAME} for Claude Code, Codex, and opencode.\n\n` +
      `The skill format is shared. The default installs to the Claude path\n` +
      `(~/.claude/skills) and the Codex path (~/.agents/skills); opencode reads\n` +
      `both, so the default covers all three tools.\n\n` +
      `Usage: npx ${SKILL_NAME} [--claude|--codex] [--opencode] [--project] [--dry-run]\n` +
      `  (default)    ~/.claude/skills + ~/.agents/skills   Claude Code, Codex, opencode\n` +
      `  --claude     Claude path only (~/.claude/skills)\n` +
      `  --codex      Codex path only (~/.agents/skills)\n` +
      `  --opencode   also opencode's native dir (~/.config/opencode/skills)\n` +
      `  --project    repo-local (./.claude + ./.agents) instead of $HOME\n` +
      `  --dry-run    list files without writing`
    );
    return;
  }
  console.log(`${SKILL_NAME} installer - runtime files: ${RUNTIME.join(', ')}`);
  for (const dest of destinations(args)) installTo(dest, args.dryRun);
  console.log('\ndone.');
}

main();
