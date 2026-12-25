import { build } from 'esbuild';
import { mkdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const rootDir = path.resolve(__dirname, '..');
const outDir = path.join(rootDir, 'dist', 'test');

mkdirSync(outDir, { recursive: true });

await build({
  entryPoints: [path.join(rootDir, 'test', 'csv.test.ts')],
  outfile: path.join(outDir, 'csv.test.js'),
  bundle: true,
  platform: 'node',
  format: 'cjs',
  target: 'node22',
});
