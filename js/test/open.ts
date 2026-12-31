// Holds the built @pagehtml/document against the test suite of the standard, and runs the examples of its README as whoever
// copies them would.
import { execFileSync } from 'node:child_process';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import type { Api, PageHTML } from '../open/src/types';
import { rulesIn, sameFile, unlike, type Json } from './compare';

/** What the reading does not keep yet: a foot of a table that is written before its rows is read after them. */
const KNOWN = ['core/access-order'];

/** A file told in the words of the suite. Soft hyphens and the space at an end are not in them. */
const shown = (s: string) => s.replace(/\u00ad/g, '').replace(/[ \n]+$/, '');
function said({ open, check }: Api, html: string) {
  const f: PageHTML = open(html), full = f.paragraphs.filter((p) => p.text);
  return {
    reported: !check(html, { content: true }).valid, edition: f.edition, text: full.map((p) => shown(p.text)), names: full.map((p) => p.name ?? null), hidden: f.hidden,
    notes: f.notes.map((n) => ({ id: n.id, text: n.paragraphs.map((p) => shown(p.text)).join('\n'), call: n.call ?? '' })),
    links: [...f.paragraphs, ...f.notes.flatMap((n) => n.paragraphs)].flatMap((p) => p.pieces).filter((p) => p.link !== undefined).map((p) => ({ text: p.text, opens: p.opens ? p.link! : null })),
  };
}
/** `dir`: the built package. `SUITE`: the tests of the standard, a folder for each module. What is wrong, and how much was run. */
export async function runSuite(dir: string, SUITE: string, show = false): Promise<{ bad: string[]; ran: string }> {
  const api = (await import(pathToFileURL(join(dir, 'index.js')).href)) as Api, { open, check } = api, bad: string[] = [];
  let read = 0, saved = 0, checked = 0;
  for (const rule of rulesIn(SUITE)) {
    const file = (f: string) => readFileSync(join(SUITE, rule, f), 'utf8');
    for (const [i, t] of (JSON.parse(file('test.json')).tests as Record<string, any>[]).entries()) {
      const name = `${rule} ${i + 1}`;
      if (t.kind === 'read') { read++; const got = said(api, file(t.file)), not = ((t.rightIsOneOf ?? [t.right]) as Json[]).map((r) => unlike(r, got)).sort((a, b) => a.length - b.length)[0]; if (!!not.length !== KNOWN.includes(rule)) bad.push(`${name}: ${not.slice(0, 3).join('; ')}`); }
      if (t.kind === 'check') { checked++; const o = { sealed: t.sealed, content: !t.whole, ...(rule === 'core/file-name' ? { name: t.invalid } : {}) }; if (!check(file(t.invalid), o).findings.some((f) => f.rule === t.finding.rule && f.line === t.finding.line && f.column === t.finding.column)) bad.push(`${name}: not found`); }
      // Of the edits of the suite, this package has the one that puts text in.
      if (t.kind === 'save' && t.edit.insert !== undefined && !t.edit.do) {
        saved++;
        const f = open(file(t.file)), p = [...f.paragraphs, ...f.notes.flatMap((n) => n.paragraphs)].find((x) => x.text.includes(t.edit.find));
        if (!p) { bad.push(`${name}: no "${t.edit.find}"`); continue; }
        f.replace(p.id, t.edit.find, t.edit.find + t.edit.insert);
        let out: string | null = null; try { out = f.save(); } catch (e) { if ((e as Error).name !== 'LockedError') throw e; }
        if (t.right === null ? out !== null : out === null || !sameFile(out, file(t.right))) bad.push(`${name}: another file`);
      }
    }
  }
  // The examples of the README, run as whoever copies them would, with the package as it is installed.
  const tmp = mkdtempSync(join(tmpdir(), 'pagehtml-open-')), examples = [...readFileSync(join(dir, 'README.md'), 'utf8').matchAll(/```js example\n([^]*?)```/g)].map((m) => m[1]);
  mkdirSync(join(tmp, 'node_modules/@pagehtml'), { recursive: true }); cpSync(dir, join(tmp, 'node_modules/@pagehtml/document'), { recursive: true });
  writeFileSync(join(tmp, 'book.page.html'), api.write({ title: 'Maps', language: 'en', blocks: [{ heading: 1, text: 'Maps' }, { text: ['A draft map is an ', { text: 'argument', italic: true }, '.', { note: 'So says a teacher of mine.' }] }] }));
  examples.forEach((code, i) => { const f = join(tmp, `${i}.mjs`); writeFileSync(f, code); try { const out = execFileSync('node', [f], { cwd: tmp, encoding: 'utf8', stdio: 'pipe' }); if (show) console.log(out); } catch (e) { bad.push(`example ${i + 1}: ${(e as { stderr: string }).stderr.slice(0, 500)}`); } });
  for (const f of ['book-2.html', 'new.html']) if (!existsSync(join(tmp, f)) || !check(readFileSync(join(tmp, f)), { content: true }).valid) bad.push(`the examples do not make a valid ${f}`);
  rmSync(tmp, { recursive: true, force: true });
  return { bad, ran: `of the suite ${read} read, ${saved} saved, ${checked} checked; ${examples.length} examples` };
}
