import * as esbuild from 'esbuild';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const rootDir = path.resolve(__dirname, '..');
const distDir = path.join(rootDir, 'dist');

async function build() {
  await fs.mkdir(path.join(distDir, 'main'), { recursive: true });
  await fs.mkdir(path.join(distDir, 'preload'), { recursive: true });
  await fs.mkdir(path.join(distDir, 'renderer'), { recursive: true });
  await fs.mkdir(path.join(distDir, 'tests'), { recursive: true });

  await Promise.all([
    esbuild.build({
      entryPoints: [path.join(rootDir, 'src/main/main.ts')],
      outfile: path.join(distDir, 'main/main.js'),
      bundle: true,
      platform: 'node',
      format: 'cjs',
      target: 'node22',
      external: ['electron'],
      sourcemap: false,
    }),
    esbuild.build({
      entryPoints: [path.join(rootDir, 'src/preload/preload.ts')],
      outfile: path.join(distDir, 'preload/preload.js'),
      bundle: true,
      platform: 'node',
      format: 'cjs',
      target: 'node22',
      external: ['electron'],
      sourcemap: false,
    }),
    esbuild.build({
      entryPoints: [path.join(rootDir, 'src/renderer/app.ts')],
      outfile: path.join(distDir, 'renderer/app.js'),
      bundle: true,
      platform: 'browser',
      format: 'iife',
      target: 'chrome130',
      sourcemap: false,
    }),
    esbuild.build({
      entryPoints: [path.join(rootDir, 'tests/settlement.test.ts')],
      outfile: path.join(distDir, 'tests/settlement.test.js'),
      bundle: true,
      platform: 'node',
      format: 'cjs',
      target: 'node22',
      external: ['node:test', 'node:assert/strict', 'node:fs', 'node:fs/promises', 'node:os', 'node:path'],
      sourcemap: false,
    }),
    fs.copyFile(
      path.join(rootDir, 'src/renderer/index.html'),
      path.join(distDir, 'renderer/index.html')
    ),
    fs.copyFile(
      path.join(rootDir, 'src/renderer/styles.css'),
      path.join(distDir, 'renderer/styles.css')
    ),
  ]);
}

build().catch((err) => {
  console.error('Build failed:', err);
  process.exit(1);
});
