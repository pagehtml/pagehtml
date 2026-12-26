// Builds what is published of @pagehtml/document into dist/: one file with nothing to install, its types, and the notices of
// what is inside it.
import { build } from 'esbuild';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { noticesOf } from '../../check/node/build';

const HERE = join(import.meta.dirname, '..'), OUT = join(HERE, 'dist');
const own = JSON.parse(readFileSync(join(HERE, 'package.json'), 'utf8')) as Record<string, unknown>;

export async function buildOpen(): Promise<{ dir: string; bytes: number }> {
  rmSync(OUT, { recursive: true, force: true }); mkdirSync(OUT);
  const lib = await build({ bundle: true, format: 'esm', target: 'es2022', legalComments: 'none', metafile: true, logLevel: 'warning', absWorkingDir: HERE, entryPoints: ['src/index.ts'], outfile: 'dist/index.js', platform: 'neutral', mainFields: ['module', 'main'], minifySyntax: true });
  const js = readFileSync(join(OUT, 'index.js'), 'utf8');
  // The paths of our folders, that esbuild says in comments, are of no use to anyone.
  writeFileSync(join(OUT, 'index.js'), js.replace(/^ *\/\/ (?:\.\.\/|src\/|node_modules).*\n/gm, ''));
  writeFileSync(join(OUT, 'THIRD-PARTY-NOTICES.txt'), `${noticesOf(Object.keys(lib.metafile.inputs).map((f) => join(HERE, f)))}\n`);
  writeFileSync(join(OUT, 'index.d.ts'), `${readFileSync(join(HERE, 'src/types.ts'), 'utf8').replace(/^\/\/ What this.*\n/, '')}
export declare const open: Api['open'];
export declare const write: Api['write'];
export declare const check: Api['check'];
/** Thrown by save(): the file says something that this package may not write over. */
export declare class LockedError extends Error { readonly reasons: string[] }
/** Thrown by write(): what was asked for cannot be a valid file. */
export declare class InvalidError extends Error { readonly findings: Finding[] }
`);
  for (const f of ['README.md', 'LICENSE', 'NOTICE']) writeFileSync(join(OUT, f), readFileSync(join(HERE, f)));
  const { name, description, version, license } = own;
  // What is published is this folder. The package of the source stays `private`, so it cannot go out by mistake.
  writeFileSync(join(OUT, 'package.json'), `${JSON.stringify({ name, version, description, license, type: 'module', main: 'index.js', types: 'index.d.ts', exports: { '.': { types: './index.d.ts', default: './index.js' } }, engines: { node: '>=20' }, homepage: 'https://pagehtml.org', repository: { type: 'git', url: 'git+https://github.com/pagehtml/pagehtml.git', directory: 'js/open' }, bugs: 'https://github.com/pagehtml/pagehtml/issues', keywords: ['pagehtml', 'html', 'documents', 'footnotes', 'paged-media'], publishConfig: { access: 'public' }, sideEffects: false }, null, 2)}\n`);
  return { dir: OUT, bytes: readFileSync(join(OUT, 'index.js')).length };
}
if (process.argv[1] && dirname(process.argv[1]) === import.meta.dirname) { const r = await buildOpen(); console.log(`${r.dir}: ${Math.round(r.bytes / 1024)} KB`); }
