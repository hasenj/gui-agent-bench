import { build } from 'esbuild';
import { copyFileSync, mkdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const rootDir = path.resolve(__dirname, '..');
const srcDir = path.join(rootDir, 'src');
const distDir = path.join(rootDir, 'dist');

mkdirSync(distDir, { recursive: true });

await Promise.all([
  build({
    entryPoints: [path.join(srcDir, 'main.ts')],
    outfile: path.join(distDir, 'main.js'),
    bundle: true,
    platform: 'node',
    format: 'cjs',
    target: 'node22',
    external: ['electron'],
    sourcemap: false,
  }),
  build({
    entryPoints: [path.join(srcDir, 'preload.ts')],
    outfile: path.join(distDir, 'preload.js'),
    bundle: true,
    platform: 'node',
    format: 'cjs',
    target: 'node22',
    external: ['electron'],
    sourcemap: false,
  }),
  build({
    entryPoints: [path.join(srcDir, 'renderer.ts')],
    outfile: path.join(distDir, 'renderer.js'),
    bundle: true,
    platform: 'browser',
    format: 'iife',
    target: 'chrome130',
    sourcemap: false,
  }),
]);

copyFileSync(path.join(srcDir, 'index.html'), path.join(distDir, 'index.html'));
copyFileSync(path.join(srcDir, 'styles.css'), path.join(distDir, 'styles.css'));
