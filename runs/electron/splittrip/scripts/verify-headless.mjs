import { spawn } from 'node:child_process';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
const electronPath = require('electron');

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const projectDir = path.resolve(__dirname, '..');
const repoRoot = path.resolve(projectDir, '../../..');
const screenshotDir = path.join(repoRoot, 'screenshots/electron/splittrip');

async function main() {
  const tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'splittrip-headless-'));
  const tempDataPath = path.join(tempDir, 'splittrip-data.json');

  try {
    const child = spawn(electronPath, [projectDir], {
      env: {
        ...process.env,
        SPLITTRIP_HEADLESS_VERIFY: '1',
        SPLITTRIP_DATA_PATH: tempDataPath,
        SPLITTRIP_SCREENSHOT_DIR: screenshotDir,
      },
      stdio: ['ignore', 'pipe', 'pipe'],
    });

    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (chunk) => {
      stdout += chunk.toString();
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk.toString();
    });

    const exitCode = await new Promise((resolve, reject) => {
      const timeout = setTimeout(() => {
        child.kill('SIGKILL');
        reject(new Error('Headless Electron verification timed out after 30s'));
      }, 30000);

      child.on('error', (err) => {
        clearTimeout(timeout);
        reject(err);
      });

      child.on('close', (code) => {
        clearTimeout(timeout);
        resolve(code ?? 1);
      });
    });

    if (exitCode !== 0) {
      console.error('Headless verify stderr:\n', stderr);
      console.error('Headless verify stdout:\n', stdout);
      process.exit(exitCode);
    }

    process.stdout.write(stdout);
  } finally {
    await fs.rm(tempDir, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
