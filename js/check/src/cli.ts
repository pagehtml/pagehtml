// pagehtml-check: the checker as a command. Exit code 0: every file is valid. 1: one is not. 2: a file could not be read.
import { readFileSync } from 'node:fs';
import { basename } from 'node:path';
import { brotliDecompressSync } from 'node:zlib';
import { setBrotliDecoder } from '../../fonts/woff2';
import { check, EDITION } from './index';

declare const VERSION: string;
const HELP = `Usage: pagehtml-check [options] <file.html> ...

Checks files against PageHTML edition ${EDITION}: the rule that is broken, the line and the column.

  --content   it is content, with no renderer in it yet. Without this, a file with none is not valid
  --sealed    also hold the file to what a file for others is: all its letters are in its own fonts
  --json      one JSON document for all files
  --quiet     errors only, no advice
  --version, --help

Exit code: 0 all are valid, 1 one is not, 2 one could not be read.`;

setBrotliDecoder((d) => new Uint8Array(brotliDecompressSync(d)));
const args = process.argv.slice(2), files = args.filter((a) => !a.startsWith('--')), has = (o: string) => args.includes(`--${o}`);
/** Words of a file go to a terminal: what would move its cursor or break the line is shown, and not done. */
const plain = (s: string) => s.replace(/[\u0000-\u001f\u007f-\u009f\u2028\u2029]/g, (c) => `\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`);
const unknown = args.find((a) => a.startsWith('--') && !['content', 'sealed', 'json', 'quiet', 'version', 'help'].includes(a.slice(2)));
if (has('version')) console.log(VERSION);
else if (has('help')) console.log(HELP);
else if (unknown || !files.length) { console.error(unknown ? `Unknown option: ${unknown}\n\n${HELP}` : HELP); process.exitCode = 2; }
else {
  const all: unknown[] = [];
  let code = 0;
  for (const file of files) {
    let bytes: Uint8Array;
    try { bytes = readFileSync(file); } catch (e) { console.error(`${file}: ${(e as Error).message}`); code = 2; continue; }
    const r = check(bytes, { name: basename(file), sealed: has('sealed'), content: has('content') });
    if (!r.valid && code === 0) code = 1;
    const shown = r.findings.filter((f) => f.level === 'error' || !has('quiet'));
    if (has('json')) { all.push({ file, ...r, findings: shown }); continue; }
    for (const f of shown) console.log(`${file}:${f.line}:${f.column}: ${f.level}: ${plain(f.what)}${f.count > 1 ? ` (${f.count} times)` : ''} [${f.module ? `${f.module}:` : ''}${f.rule}]`);
    for (const u of r.unread) console.log(`${file}: the font ${plain(u.family)} was not checked: ${plain(u.why)}`);
    console.log(`${file}: ${r.valid ? (has('content') ? 'valid content' : 'valid') : 'not valid'}`);
  }
  if (has('json')) console.log(JSON.stringify({ edition: EDITION, files: all }, null, 2));
  process.exitCode = code;
}
