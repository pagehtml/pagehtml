// A new file, of the core alone. What it makes is held to the standard before it is given.
import { check } from '../../check/src/index';
import { fromRight } from '../../document/content';
import { toBase64 } from '../../document/write';
import type { Block, Finding, ListBlock, NewDocument, NewFont, Styled, Text } from './types';

/** What was asked for cannot be a valid file. */
export class InvalidError extends Error {
  constructor(readonly findings: Finding[]) { super(`the file would not be valid: ${findings.map((f) => `${f.what} [${f.rule}]`).join('; ')}`); this.name = 'InvalidError'; }
}

const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const LENGTH = String.raw`\d+(?:\.\d+)?(?:mm|cm|in|pt|px)`;
/** What goes into CSS is of a known form, so that no text of a caller becomes a rule. */
function css(what: string, value: string, form: string): string {
  if (!new RegExp(`^(?:${form})$`, 'i').test(value)) throw new TypeError(`${what}: "${value}" is not of a form that this package knows`);
  return value;
}
const starts = (b: Uint8Array, ...with_: number[]) => with_.every((x, i) => b[i] === x);
function fontKind(b: Uint8Array): string {
  if (starts(b, 0x77, 0x4f, 0x46, 0x32)) return 'woff2';
  if (starts(b, 0x77, 0x4f, 0x46, 0x46)) return 'woff';
  if (starts(b, 0, 1, 0, 0) || starts(b, 0x74, 0x72, 0x75, 0x65)) return 'ttf';
  throw new TypeError('a font is not WOFF2, WOFF or TrueType');
}
function imageKind(b: Uint8Array): string {
  if (starts(b, 0x89, 0x50, 0x4e, 0x47)) return 'png';
  if (starts(b, 0xff, 0xd8, 0xff)) return 'jpeg';
  throw new TypeError('an image is not PNG or JPEG');
}
const quoted = (family: string) => `"${css('a family', family, String.raw`[^"\\<>{};\n]+`)}"`;

export function write(d: NewDocument): string {
  let count = 0;
  /** The notes called since the last block they can stand after. */
  let notes: string[] = [];
  const said = (o: { id?: string; language?: string; direction?: string }) => `${o.id !== undefined ? ` id="${esc(o.id)}"` : ''}${o.language ? ` lang="${esc(o.language)}"` : ''}${o.direction ? ` dir="${css('a direction', o.direction, 'rtl|ltr')}"` : ''}`;
  const plain = (s: string) => esc(s).replace(/\r?\n/g, '<br>');
  const inline = (t: Text, inNote = false): string => (typeof t === 'string' ? [t] : t).map((p) => {
    if (typeof p === 'string') return plain(p);
    if ('note' in p) {
      if (inNote) throw new TypeError('a note inside a note');
      const n = ++count, id = `note-${n}`, at = notes.length;
      notes.push(''); notes[at] = `<aside role="doc-footnote" id="${id}"><p><sup>${n}</sup> ${inline(p.note, true)}</p></aside>`;
      return `<a href="#${id}" role="doc-noteref"><sup>${n}</sup></a>`;
    }
    return styled(p);
  }).join('');
  const styled = (p: Styled): string => {
    let out = plain(p.text);
    for (const [on, tag] of [[p.raised, 'sup'], [p.lowered, 'sub'], [p.strike, 's'], [p.underline, 'u'], [p.italic, 'em'], [p.bold, 'strong']] as const) if (on) out = `<${tag}>${out}</${tag}>`;
    if (p.language || p.direction) out = `<span${said(p)}>${out}</span>`;
    if (p.link !== undefined) { if (!/^(?:https?:|mailto:|tel:|#.)/i.test(p.link)) throw new TypeError(`"${p.link}" is not an address that a reader opens`); out = `<a href="${esc(p.link)}">${out}</a>`; }
    return out;
  };
  const taken = (): string => { const all = notes.join(''); notes = []; return all; };
  const style = (...rules: (string | false | undefined)[]): string => { const all = rules.filter(Boolean).join('; '); return all ? ` style="${all}"` : ''; };
  const list = (b: ListBlock, more = ''): string => {
    const tag = b.list === 'numbered' ? 'ol' : 'ul';
    if (b.start !== undefined && !Number.isInteger(b.start)) throw new TypeError('start is not a whole number');
    return `<${tag}${said(b)}${b.start !== undefined && tag === 'ol' ? ` start="${b.start}"` : ''}${more}>${b.items.map((i) => {
      const own = typeof i === 'object' && !Array.isArray(i), text = inline(own ? i.text : i), after = taken();
      return `<li>${text}${after}${own ? list(i.list) : ''}</li>`;
    }).join('')}</${tag}>`;
  };
  const block = (b: Block): string => {
    const page = b.newPage && 'break-before: page';
    if ('heading' in b) { if (![1, 2, 3, 4, 5, 6].includes(b.heading)) throw new TypeError('a heading is from 1 to 6'); return `<h${b.heading}${said(b)}${style(page)}>${inline(b.text)}</h${b.heading}>${taken()}`; }
    if ('list' in b) return list(b, style(page));
    if ('quote' in b) return `<blockquote${said(b)}${style(page)}>${b.quote.map((t) => `<p>${inline(t)}</p>${taken()}`).join('')}</blockquote>`;
    if ('image' in b) {
      const img = `<img src="data:image/${imageKind(b.image)};base64,${toBase64(b.image)}" alt="${esc(b.alt)}"${style(b.width !== undefined && `width: ${css('a width', b.width, LENGTH)}`)}>`;
      return `<figure${said(b)}${style(page)}><p>${img}</p>${b.caption !== undefined ? `<figcaption>${inline(b.caption)}</figcaption>` : ''}</figure>${taken()}`;
    }
    if ('table' in b) {
      const caption = b.caption !== undefined ? `<caption>${inline(b.caption)}</caption>` : '', after = taken(), head = b.head ?? 0;
      const row = (cells: Text[], tag: string) => `<tr>${cells.map((c) => `<${tag}>${inline(c)}${taken()}</${tag}>`).join('')}</tr>`;
      return `<table${said(b)}${style(page)}>${caption}${head ? `<thead>${b.table.slice(0, head).map((r) => row(r, 'th')).join('')}</thead>` : ''}<tbody>${b.table.slice(head).map((r) => row(r, 'td')).join('')}</tbody></table>${after}`;
    }
    return `<p${said(b)}${style(page, b.align && `text-align: ${css('align', b.align, 'start|end|center|justify')}`)}>${inline(b.text)}</p>${taken()}`;
  };
  const body = d.blocks.map(block).join('\n');

  const families = [...new Set((d.fonts ?? []).map((f) => f.family))];
  const face = (f: NewFont) => {
    const kind = fontKind(f.data), weight = f.weight ?? 400;
    if (!Number.isInteger(weight) || weight < 1 || weight > 1000) throw new TypeError('a weight is from 1 to 1000');
    return `@font-face { font-family: ${quoted(f.family)}; font-weight: ${weight}; font-style: ${f.italic ? 'italic' : 'normal'}; src: url(data:font/${kind};base64,${toBase64(f.data)}) format("${kind === 'ttf' ? 'truetype' : kind}"); }`;
  };
  const height = d.lineHeight ?? 1.4;
  if (!(height > 0 && height < 100)) throw new TypeError('lineHeight is not a number above 0');
  const direction = d.direction ?? (fromRight(d.language) ? 'rtl' : 'ltr');
  const sheet = [
    ...(d.fonts ?? []).map(face),
    `@page { size: ${css('a size', d.page?.size ?? 'A4', `A3|A4|A5|A6|B5|letter|${LENGTH}(?: ${LENGTH})?`)}; margin: ${css('a margin', d.page?.margin ?? '25mm', `${LENGTH}(?: ${LENGTH}){0,3}`)};${d.page?.numbers ? ' @bottom-center { content: counter(page); }' : ''} }`,
    `html { ${families.length ? `font-family: ${families.map(quoted).join(', ')}; ` : ''}font-size: ${css('a size of text', d.textSize ?? '11pt', LENGTH)}; line-height: ${height}; font-kerning: normal; }`,
    'h1, h2, h3, h4, h5, h6 { break-after: avoid; }',
    'img { max-width: 100%; }',
    ...(d.blocks.some((b) => 'table' in b) ? ['table { border-collapse: collapse; }', 'td, th { border: 0.5pt solid #808080; padding: 3pt 5pt; text-align: start; vertical-align: top; }'] : []),
  ].join('\n');
  const html = `<!DOCTYPE html>\n<html lang="${esc(d.language)}" dir="${css('a direction', direction, 'rtl|ltr')}">\n<head>\n<meta charset="utf-8">\n<meta name="pagehtml" content="1">\n<title>${esc(d.title)}</title>\n<style>\n${sheet}\n</style>\n</head>\n<body>\n${body}\n</body>\n</html>\n`;
  const wrong = check(html, { sealed: !!d.fonts?.length, content: true }).findings.filter((f) => f.level === 'error' || /^font-permission/.test(f.rule));
  if (wrong.length) throw new InvalidError(wrong);
  return html;
}
