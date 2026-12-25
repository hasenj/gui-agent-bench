import { packager } from '@electron/packager';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const rootDir = resolve(__dirname, '..');
const outDir = resolve(rootDir, 'out');

const appPaths = await packager({
  dir: rootDir,
  out: outDir,
  name: 'regexlab',
  platform: 'darwin',
  arch: process.arch === 'arm64' ? 'arm64' : 'x64',
  overwrite: true,
  asar: true,
  prune: true,
  appBundleId: 'dev.regexlab.app',
  appCategoryType: 'public.app-category.developer-tools',
  ignore: [
    /^\/out($|\/)/,
    /^\/src($|\/)/,
    /^\/test($|\/)/,
    /^\/scripts($|\/)/,
    /^\/dist\/renderer\/test($|\/)/,
    /^\/tsconfig.*\.json$/,
    /^\/BENCH_RESULT\.json$/,
  ],
});

console.log('Packaged app at:', appPaths.join(', '));
