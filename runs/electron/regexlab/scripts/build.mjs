import { execFileSync } from 'node:child_process';
import { copyFileSync, mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const rootDir = resolve(__dirname, '..');
const tscBin = resolve(rootDir, 'node_modules', '.bin', 'tsc');

execFileSync(tscBin, ['-p', 'tsconfig.main.json'], {
  cwd: rootDir,
  stdio: 'inherit',
});

execFileSync(tscBin, ['-p', 'tsconfig.renderer.json'], {
  cwd: rootDir,
  stdio: 'inherit',
});

const rendererDistDir = resolve(rootDir, 'dist', 'renderer');
const rendererSrcDistDir = resolve(rendererDistDir, 'src');
mkdirSync(rendererSrcDistDir, { recursive: true });

writeFileSync(
  resolve(rendererDistDir, 'package.json'),
  JSON.stringify({ type: 'module' }, null, 2) + '\n',
  'utf8'
);

copyFileSync(
  resolve(rootDir, 'src', 'index.html'),
  resolve(rendererSrcDistDir, 'index.html')
);
copyFileSync(
  resolve(rootDir, 'src', 'styles.css'),
  resolve(rendererSrcDistDir, 'styles.css')
);
