'use strict';

const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const { createServer } = require('node:http');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { test } = require('node:test');

const ROOT = path.resolve(__dirname, '..');
const INSTALLER = path.join(ROOT, 'bin', 'install.sh');
const SKILLS = {
  'operator-design-audit': { track: 'design', count: 54, chapters: [1, 2, 3, 4, 5, 6, 7, 8] },
  'operator-security-audit': { track: 'security', count: 78, chapters: [9, 10, 11, 12, 13, 14, 15, 16] },
  'operator-all-in-one-audit': { track: 'all', count: 132, chapters: Array.from({ length: 16 }, (_, i) => i + 1) },
};

function run(command, args, cwd, expectedStatus = 0) {
  const result = spawnSync(command, args, { cwd, encoding: 'utf8' });
  assert.ifError(result.error);
  assert.equal(result.status, expectedStatus, result.stdout + result.stderr);
  return result.stdout;
}

function temporaryProject(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'operator-audit-install-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

function checkLinks(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const file = path.join(dir, entry.name);
    if (entry.isDirectory()) checkLinks(file);
    else if (file.endsWith('.md')) {
      const text = fs.readFileSync(file, 'utf8');
      for (const match of text.matchAll(/\[[^\]]+\]\(([^)]+)\)/g)) {
        const target = match[1];
        if (/^(https?:|#)/.test(target)) continue;
        assert.ok(fs.existsSync(path.resolve(dir, target.split('#')[0])), `${file} has missing link ${target}`);
      }
    }
  }
}

function completeReport(ids) {
  return {
    scope: { repository: 'fixture', revision: 'abc', mode: 'full', completion: 'complete', limitations: [] },
    checks: ids.map(id => ({ id, status: 'pass', reason: 'verified fixture', evidence: ['fixture.go:1: evidence'] })),
    findings: [],
    tests: [],
  };
}

test('each skill installs alone and runs its catalog, chapters, and report validator', t => {
  for (const [name, expected] of Object.entries(SKILLS)) {
    const project = temporaryProject(t);
    run('bash', [INSTALLER, '--project', '--codex', '--skill', name], project);
    const skillsDir = path.join(project, '.agents', 'skills');
    assert.deepEqual(fs.readdirSync(skillsDir), [name]);
    const installed = path.join(skillsDir, name);
    checkLinks(installed);
    const python = process.env.PYTHON || 'python3';
    const catalog = JSON.parse(run(python, ['scripts/validate_report.py', '--list-checks'], installed));
    assert.equal(catalog.count, expected.count);
    const plan = JSON.parse(run(python, ['scripts/chapter.py', 'plan'], installed));
    assert.deepEqual(plan.default_order, expected.chapters);
    assert.equal(plan.chapters.flatMap(ch => ch.check_ids).length, expected.count);
    for (const chapter of plan.chapters) {
      const context = run(python, ['scripts/chapter.py', 'context', String(chapter.chapter)], installed);
      for (const id of chapter.check_ids) assert.ok(context.includes(id));
      const report = completeReport(chapter.check_ids);
      report.scope = { ...report.scope, mode: 'targeted', chapter: chapter.chapter, check_ids: chapter.check_ids };
      fs.writeFileSync(path.join(installed, 'chapter.json'), JSON.stringify(report));
      run(python, ['scripts/chapter.py', 'validate', String(chapter.chapter), 'chapter.json'], installed);
    }
    const report = completeReport(catalog.ids);
    fs.writeFileSync(path.join(installed, 'audit.json'), JSON.stringify(report));
    run(python, ['scripts/validate_report.py', '--track', expected.track, 'audit.json'], installed);
    run(python, ['scripts/validate_report.py', 'audit.json'], installed);
    const first = catalog.ids[0];
    report.scope = { ...report.scope, mode: 'targeted', check_ids: [first] };
    for (const check of report.checks.slice(1)) {
      check.status = 'unknown';
      check.resolution = { category: 'out_of_scope', inspected_evidence: [], missing_requirement: 'Excluded by scope', next_action: 'Expand audit scope' };
    }
    fs.writeFileSync(path.join(installed, 'audit.json'), JSON.stringify(report));
    run(python, ['scripts/validate_report.py', '--track', expected.track, 'audit.json'], installed);
    report.checks.pop();
    fs.writeFileSync(path.join(installed, 'audit.json'), JSON.stringify(report));
    run(python, ['scripts/validate_report.py', 'audit.json'], installed, 1);
    if (expected.track !== 'all') {
      assert.equal(fs.existsSync(path.join(installed, 'references', 'kb')), expected.track === 'design');
      assert.equal(fs.existsSync(path.join(installed, 'references', 'ch01.md')), expected.track === 'security');
      run(python, ['scripts/chapter.py', 'plan', '--track', 'all'], installed, 2);
      run(python, ['scripts/validate_report.py', '--track', 'all', '--list-checks'], installed, 2);
    }
  }
});

test('default installation creates all three skills in the selected tool roots', t => {
  const project = temporaryProject(t);
  run('bash', [INSTALLER, '--project', '--opencode'], project);
  for (const root of ['.claude', '.agents', '.opencode']) {
    assert.deepEqual(fs.readdirSync(path.join(project, root, 'skills')).sort(), Object.keys(SKILLS).sort());
  }
});

test('dry-run and invalid skill selection leave the project untouched', t => {
  const project = temporaryProject(t);
  run('bash', [INSTALLER, '--project', '--dry-run'], project);
  run('bash', [INSTALLER, '--project', '--skill', 'unknown'], project, 1);
  run('bash', [INSTALLER, '--project', '--skill'], project, 1);
  assert.deepEqual(fs.readdirSync(project), []);
});

test('reinstallation removes stale files and preserves the legacy skill', t => {
  const project = temporaryProject(t);
  const args = [INSTALLER, '--project', '--codex', '--skill', 'operator-design-audit'];
  run('bash', args, project);
  const root = path.join(project, '.agents', 'skills');
  fs.writeFileSync(path.join(root, 'operator-design-audit', 'stale.txt'), 'old');
  const legacy = path.join(root, 'kubernetes-operator-audit-skill');
  fs.mkdirSync(legacy);
  fs.writeFileSync(path.join(legacy, 'SKILL.md'), 'existing legacy skill');
  run('bash', args, project);
  assert.equal(fs.existsSync(path.join(root, 'operator-design-audit', 'stale.txt')), false);
  assert.equal(fs.readFileSync(path.join(legacy, 'SKILL.md'), 'utf8'), 'existing legacy skill');
});

test('npm entry point invokes the shell installer', t => {
  const project = temporaryProject(t);
  run(process.execPath, [path.join(ROOT, 'bin', 'install.js'), '--project', '--codex', '--skill', 'operator-design-audit'], project);
  assert.deepEqual(fs.readdirSync(path.join(project, '.agents', 'skills')), ['operator-design-audit']);
});

test('streamed README installer downloads skills and preserves installs on download failures', async t => {
  const project = temporaryProject(t);
  const fixture = path.join(project, 'source');
  fs.mkdirSync(path.join(fixture, 'scripts'), { recursive: true });
  for (const dir of ['references', 'skills']) fs.cpSync(path.join(ROOT, dir), path.join(fixture, dir), { recursive: true });
  for (const script of ['chapter.py', 'inventory.py', 'validate_report.py']) {
    fs.copyFileSync(path.join(ROOT, 'scripts', script), path.join(fixture, 'scripts', script));
  }
  const archivePath = path.join(project, 'source.tar.gz');
  run('tar', ['-czf', archivePath, '-C', project, 'source'], ROOT);
  const archive = fs.readFileSync(archivePath);
  const installer = fs.readFileSync(INSTALLER);
  const server = createServer((request, response) => {
    if (request.url === '/install.sh') response.end(installer);
    else if (request.url === '/archive') response.end(archive);
    else if (request.url === '/invalid') response.end('invalid archive');
    else { response.writeHead(404); response.end('not found'); }
  });
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  t.after(() => new Promise(resolve => server.close(resolve)));
  const base = 'http://127.0.0.1:' + server.address().port;
  const readme = fs.readFileSync(path.join(ROOT, 'README.md'), 'utf8');
  const remoteURL = 'https://raw.githubusercontent.com/nuromirg/kubernetes-operator-audit-skill/main/bin/install.sh';
  const examples = readme.split('\n').map(line => line.replace(/^> ?/, ''))
    .filter(line => line.startsWith('curl -fsSL ' + remoteURL));
  assert.equal(examples.length, 2);
  for (const [scenario, endpoint, expectedStatus] of [
    ['all', '/archive', 0], ['single', '/archive', 0], ['missing', '/missing', 1], ['invalid', '/invalid', 1],
  ]) {
    const target = path.join(project, scenario + ' with spaces');
    const downloads = path.join(target, 'downloads');
    fs.mkdirSync(downloads, { recursive: true });
    const skillsDir = path.join(target, '.agents', 'skills');
    const marker = path.join(skillsDir, 'operator-design-audit', 'existing.txt');
    if (expectedStatus !== 0) {
      fs.mkdirSync(path.dirname(marker), { recursive: true });
      fs.writeFileSync(marker, 'existing installation');
    }
    let command = examples[scenario === 'single' ? 1 : 0].replace(remoteURL, '"$OPERATOR_AUDIT_TEST_SCRIPT_URL"');
    if (scenario === 'single') command += ' --project';
    else command = command.replace('| bash', '| bash -s -- --project --codex');
    const result = await new Promise((resolve, reject) => {
      const child = spawn('bash', ['-o', 'pipefail', '-c', command], {
        cwd: target,
        env: { ...process.env, TMPDIR: downloads, OPERATOR_AUDIT_ARCHIVE_URL: base + endpoint, OPERATOR_AUDIT_TEST_SCRIPT_URL: base + '/install.sh' },
      });
      let output = '';
      child.stdout.on('data', data => { output += data; });
      child.stderr.on('data', data => { output += data; });
      child.on('error', reject);
      child.on('close', status => resolve({ status, output }));
    });
    if (expectedStatus === 0) assert.equal(result.status, 0, result.output);
    else assert.ok(result.status !== null && result.status !== 0, result.output);
    assert.deepEqual(fs.readdirSync(downloads), []);
    if (expectedStatus !== 0) {
      assert.equal(fs.readFileSync(marker, 'utf8'), 'existing installation');
      assert.deepEqual(fs.readdirSync(skillsDir), ['operator-design-audit']);
      continue;
    }
    const installedNames = scenario === 'single' ? ['operator-design-audit'] : Object.keys(SKILLS).sort();
    assert.deepEqual(fs.readdirSync(skillsDir).sort(), installedNames);
    for (const name of installedNames) {
      const installed = path.join(skillsDir, name);
      checkLinks(installed);
      const catalog = JSON.parse(run(process.env.PYTHON || 'python3', ['scripts/validate_report.py', '--list-checks'], installed));
      assert.equal(catalog.count, SKILLS[name].count);
    }
  }
});

test('npm package includes the skill sources and runtime without cache or eval files', () => {
  const packed = JSON.parse(run('npm', ['pack', '--ignore-scripts', '--dry-run', '--json'], ROOT))[0];
  const files = packed.files.map(file => file.path);
  assert.ok(files.includes('bin/install.sh'));
  for (const name of Object.keys(SKILLS)) assert.ok(files.includes(`skills/${name}/SKILL.md`));
  for (const script of ['chapter.py', 'inventory.py', 'validate_report.py']) {
    assert.ok(files.includes(`scripts/${script}`));
  }
  assert.ok(files.includes('references/kb/ch01.md'));
  assert.ok(files.includes('references/ch01.md'));
  assert.ok(files.every(file => !file.includes('__pycache__') && !file.endsWith('.pyc')
    && !file.startsWith('assets/') && !file.startsWith('evals/')));
});
