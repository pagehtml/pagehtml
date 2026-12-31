// An opened file: its text for whoever reads it, and a few changes that keep all the rest of the file as it was.
import { nameBlocks } from '../../document/blockid';
import { apply } from '../../document/change';
import { hiddenText } from '../../document/hidden';
import { altOf } from '../../document/image';
import { hrefIn } from '../../document/marks';
import { Doc, newBlockAfter, type Block } from '../../document/model';
import { readHtml } from '../../document/parse';
import { writeDoc } from '../../document/serialize';
import { asContent, structureOf, unsettled } from '../../document/structure';
import type { PageHTML, Paragraph, Piece, Note } from './types';

/** The file says something this package may not write over. */
export class LockedError extends Error {
  constructor(readonly reasons: string[]) { super(`the file must not be written over: ${reasons.join('; ')}`); this.name = 'LockedError'; }
}

type Node = { nodeName: string; tagName?: string; value?: string; attrs?: { name: string; value: string }[]; childNodes?: Node[] };
const attr = (n: Node | undefined, name: string) => n?.attrs?.find((a) => a.name === name)?.value;
const OPENS = /^(?:https?:|mailto:|tel:)/i;
const unescaped = (s: string) => { try { return decodeURIComponent(s); } catch { return s; } };

/** A paragraph as it is seen, and for each of its characters the place in the block; -1: of an image, which no text can be put in. */
interface Seen { paragraph: Paragraph; places: number[]; hidden: string[] }

export function open(file: Uint8Array | string): PageHTML {
  const source = typeof file === 'string' ? file : new TextDecoder('utf-8').decode(file);
  const read = readHtml(source, undefined, { hidden: true }), doc = new Doc(read.blocks);
  const root = read.tree.root as Node, structure = structureOf(root), locked = unsettled(structure);
  const ids = new Set<string>(); let html: Node | undefined, title = '';
  const stack = [root];
  while (stack.length) {
    const n = stack.pop()!, id = attr(n, 'id');
    if (id) ids.add(id);
    if (n.tagName === 'html') html ??= n;
    if (n.tagName === 'title') title ||= (n.childNodes ?? []).map((c) => c.value ?? '').join('').trim();
    stack.push(...(n.childNodes ?? []));
  }
  let changed = false, all: { paragraphs: Paragraph[]; notes: Note[]; hidden: string[] } | undefined;

  const seen = (b: Block): Seen => {
    const pieces: Piece[] = [], places: number[] = [], hidden: string[] = [];
    for (const r of b.runs?.length ? b.runs : [{ start: 0, end: b.text.length, style: undefined }]) {
      if (r.end <= r.start) continue;
      if (b.format?.hidden || hiddenText(r.style)) { hidden.push(b.text.slice(r.start, r.end)); continue; }
      const image = 'image' in r ? r.image : undefined, text = image ? altOf(image) : b.text.slice(r.start, r.end), link = hrefIn(r.style), call = 'note' in r ? r.note : undefined;
      for (let i = 0; i < text.length; i++) places.push(image ? -1 : r.start + i);
      pieces.push({
        text, ...((r.style?.fontWeight ?? 400) >= 600 ? { bold: true } : {}), ...(r.style?.fontStyle === 'italic' ? { italic: true } : {}),
        ...(call !== undefined ? { call } : link !== undefined ? { link, opens: OPENS.test(link) || (link.startsWith('#') && (ids.has(link.slice(1)) || ids.has(unescaped(link.slice(1))))) } : {}),
        ...(image ? { image: { src: image.src, alt: altOf(image) } } : {}),
      });
    }
    const heading = /^h([1-6])$/.exec(b.type)?.[1];
    return { places, hidden, paragraph: { id: b.id, text: pieces.map((p) => p.text).join(''), pieces, direction: b.dir, ...(heading ? { heading: +heading } : {}), ...(b.blockId ? { name: b.blockId } : {}) } };
  };
  const readAll = () => {
    if (all) return all;
    const out = { paragraphs: [] as Paragraph[], notes: [] as Note[], hidden: [] as string[] }, notes = new Map<string, Note>(), calls = new Map<string, string>(), tables = new Map<unknown, number>();
    for (const b of doc.blocks) {
      const { paragraph, hidden } = seen(b);
      out.hidden.push(...hidden);
      if (b.cell) { const t = b.cell.table; if (!tables.has(t)) tables.set(t, tables.size); paragraph.cell = { table: tables.get(t)!, row: b.cell.row, column: b.cell.col }; }
      // What is hidden whole is no paragraph. An empty one is, for whoever writes in it.
      if (hidden.length && !paragraph.text) continue;
      if (b.note === undefined) {
        out.paragraphs.push(paragraph);
        let last: string | undefined; const here = new Map<string, string>();
        for (const p of paragraph.pieces) { if (p.call !== undefined) here.set(p.call, last === p.call ? here.get(p.call)! + p.text : here.get(p.call) ?? p.text); last = p.call; }
        for (const [id, text] of here) if (!calls.has(id)) calls.set(id, text);
      } else {
        let n = notes.get(b.note);
        if (!n) { notes.set(b.note, n = { id: b.note, paragraphs: [] }); out.notes.push(n); }
        n.paragraphs.push(paragraph);
      }
    }
    for (const n of out.notes) { const call = calls.get(n.id); if (call !== undefined) n.call = call; }
    return (all = out);
  };
  const blockOf = (id: number): Block => { if (!doc.has(id)) throw new RangeError(`there is no paragraph ${id}`); return doc.get(id); };
  const touched = () => { changed = true; all = undefined; };
  const plain = (text: string): string => text.replace(/[ \t\r\f]+/g, ' ');

  return {
    edition: structure.edition ?? null, title, language: attr(html, 'lang')?.trim() ?? '', locked, renderer: structure.part === 'sure' && !!structure.nodes.length,
    get paragraphs() { return readAll().paragraphs; },
    get notes() { return readAll().notes; },
    get hidden() { return readAll().hidden; },
    replace(id, find, text) {
      const b = blockOf(id), { paragraph, places } = seen(b), at = paragraph.text.indexOf(find);
      if (at < 0) throw new RangeError(`"${find}" is not in paragraph ${id}`);
      const from = at < places.length ? places[at] : at ? places[at - 1] + 1 : 0, taken = places.slice(at, at + find.length);
      if (from < 0 || taken.some((p, i) => p !== from + i)) throw new RangeError(`"${find}" goes over an image or over hidden text`);
      if (b.runs?.some((r) => r.note !== undefined && r.start < from + find.length && r.end > from)) throw new RangeError(`"${find}" goes over the call of a note`);
      if (!find && paragraph.text) throw new RangeError('nothing to look for');
      const put = plain(text), to = from + find.length, more = put.length - find.length, own = b.runs?.findIndex((r) => (find ? r.end > from : r.end >= from)) ?? -1;
      // The new text is in the run where the old one starts, so it looks as that did also when all of the run goes.
      const runs = b.runs?.map((r, i) => (i < own ? r : i === own ? { ...r, end: r.end > to ? r.end + more : from + put.length } : { ...r, start: Math.max(r.start, to) + more, end: Math.max(r.end, to) + more })).filter((r, i) => i === own || r.end > r.start);
      apply(doc, { type: 'setText', block: id, text: b.text.slice(0, from) + put + b.text.slice(to), ...(runs?.length ? { runs } : {}) });
      touched();
    },
    insertAfter(id, text) {
      const b = blockOf(id), now = doc.newId(), made = newBlockAfter(doc, id);
      // The look of the paragraph, and not of its last words: they may be a link, or the raised number of a note.
      if (made.type === b.type) made.runs = b.format?.base ? [{ start: 0, end: 0, style: b.format.base }] : undefined;
      apply(doc, { type: 'insert', after: id, block: { ...made, id: now } });
      apply(doc, { type: 'setText', block: now, text: plain(text) });
      touched();
      return now;
    },
    remove(id) {
      const b = blockOf(id), call = b.runs?.find((r) => r.note !== undefined)?.note;
      if (call !== undefined && b.note === undefined) throw new RangeError(`paragraph ${id} calls the note ${call}`);
      if (b.note !== undefined && doc.blocks.filter((x) => x.note === b.note).length === 1) throw new RangeError(`paragraph ${id} is all that the note ${b.note} has`);
      if (b.cell && doc.blocks.filter((x) => x.cell === b.cell).length === 1) throw new RangeError(`paragraph ${id} is all that its cell has`);
      if (doc.blocks.length === 1) throw new RangeError(`paragraph ${id} is all that the document has`);
      apply(doc, { type: 'remove', block: id });
      touched();
    },
    save() {
      if (!changed) return source;
      if (locked.length) throw new LockedError(locked);
      nameBlocks(doc);
      return asContent(structure, () => writeDoc(doc));
    },
  };
}
