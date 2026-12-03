#!/usr/bin/env node
'use strict';

// Keep the npm entry point on the same shell installer as checkout installs.
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const result = spawnSync('bash', [path.join(__dirname, 'install.sh'), ...process.argv.slice(2)], { stdio: 'inherit' });
if (result.error) {
  console.error(result.error.message);
  process.exitCode = 1;
} else {
  process.exitCode = result.status === null ? 1 : result.status;
}
