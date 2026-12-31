// Builds what is published of @pagehtml/check into dist/: one file with nothing to install, its types, and the
// notices of what is inside it. The site takes the browser's file from here too.
import { build } from 'esbuild';
import { chmodSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

const HERE = join(import.meta.dirname, '..'), OUT = join(HERE, 'dist');
const own = JSON.parse(readFileSync(join(HERE, 'package.json'), 'utf8')) as Record<string, unknown> & { version: string };

/** The licences of the packages in the file, from the packages themselves. */
export function noticesOf(inputs: string[]): string {
  const roots = new Set(inputs.filter((f) => f.includes('node_modules')).map((f) => /^(.*node_modules\/(?:@[^/]+\/[^/]+|[^/]+))\//.exec(f)![1]));
  return [...roots].map((r) => {
    const p = JSON.parse(readFileSync(join(r, 'package.json'), 'utf8')) as { name: string; version: string; license: string }, file = readdirSync(r).find((x) => /^licen[cs]e/i.test(x));
    if (!file) throw new Error(`${p.name}: no licence to put in the package`);
    return `${p.name} ${p.version} (${p.license})\n\n${readFileSync(join(r, file), 'utf8').trim()}`;
  }).sort().join('\n\n---\n\n');
}

export async function buildCheck(): Promise<{ dir: string; bytes: number }> {
  rmSync(OUT, { recursive: true, force: true }); mkdirSync(OUT);
  const common = { bundle: true, format: 'esm', target: 'es2022', legalComments: 'none', metafile: true, logLevel: 'warning', absWorkingDir: HERE, define: { VERSION: JSON.stringify(own.version) } } as const;
  const [lib] = await Promise.all([
    build({ ...common, entryPoints: ['src/index.ts'], outfile: 'dist/index.js', platform: 'neutral', mainFields: ['module', 'main'], minifySyntax: true }),
    build({ ...common, entryPoints: ['src/cli.ts'], outfile: 'dist/cli.js', platform: 'node', banner: { js: '#!/usr/bin/env node' } }),
  ]);
  chmodSync(join(OUT, 'cli.js'), 0o755);
  writeFileSync(join(OUT, 'THIRD-PARTY-NOTICES.txt'), `${noticesOf(Object.keys(lib.metafile.inputs).map((f) => join(HERE, f)))}\n`);
  writeFileSync(join(OUT, 'index.d.ts'), `${TYPES}`);
  for (const f of ['README.md', 'LICENSE', 'NOTICE']) if (existsSync(join(HERE, f))) writeFileSync(join(OUT, f), readFileSync(join(HERE, f)));
  // What is published is this folder. The package of the source stays `private`, so it cannot go out by mistake.
  const { description, version, license } = own;
  writeFileSync(join(OUT, 'package.json'), `${JSON.stringify({ name: own.name, version, description, license, type: 'module', main: 'index.js', types: 'index.d.ts', exports: { '.': { types: './index.d.ts', default: './index.js' } }, bin: { 'pagehtml-check': 'cli.js' }, engines: { node: '>=20' }, homepage: 'https://pagehtml.org', bugs: 'https://github.com/pagehtml/pagehtml/issues', keywords: ['pagehtml', 'html', 'validator', 'documents', 'paged-media'], publishConfig: { access: 'public' }, sideEffects: false }, null, 2)}\n`);
  return { dir: OUT, bytes: readFileSync(join(OUT, 'index.js')).length };
}

const TYPES = `/** One thing that is not as the standard says. */
export interface Finding {
  /** The rule, by its id: https://pagehtml.org/1/core/#<id>. */
  rule: string;
  /** The module whose rule it is, at https://pagehtml.org/1/<module>/#<id>. None: of the core. */
  module?: string;
  /** A rule that is broken, or a recommendation that is not followed. */
  level: 'error' | 'advice';
  what: string;
  /** From 1. */
  line: number;
  column: number;
  /** Characters before it. */
  offset: number;
  /** How many there are at this place. */
  count: number;
}
export interface Options {
  /** The name of the file, to check that too. */
  name?: string;
  /** Hold it to what a file for others is: every character that is drawn is in a font of the file. */
  sealed?: boolean;
  /** It is content, with no renderer in it yet. Without this, it is held to be a whole PageHTML file. */
  content?: boolean;
}
export interface Report {
  /** No rule is broken. Advice does not count. */
  valid: boolean;
  findings: Finding[];
  /** Rules for a writer that no program can check in this file, or that were not asked for. */
  untested: string[];
  /** Fonts that could not be read, so their rules were not checked. */
  unread: { family: string; why: string }[];
}
/** The edition of the standard that is checked. */
export declare const EDITION: number;
/** Check a file: its bytes, or its text. */
export declare function check(file: Uint8Array | string, options?: Options): Report;
`;

if (process.argv[1] && dirname(process.argv[1]) === import.meta.dirname) { const r = await buildCheck(); console.log(`${r.dir}: ${Math.round(r.bytes / 1024)} KB`); }
