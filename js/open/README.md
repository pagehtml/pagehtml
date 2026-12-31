# @pagehtml/document

Writes the content of new [PageHTML](https://pagehtml.org) files, opens and changes files that exist, and checks both. It works in Node and in a browser, opens no file and no connection, and has no dependencies to install.

**This is version 0:** names may still change.

## Read a file

```js example
import { readFileSync } from 'node:fs';
import { open } from '@pagehtml/document';

const file = open(readFileSync('book.page.html'));
console.log(file.title, file.language);
for (const p of file.paragraphs) console.log(p.heading ? `# ${p.text}` : p.text);
for (const n of file.notes) console.log(n.call, n.paragraphs.map((p) => p.text).join('\n'));
```

Text that the file hides is in `hidden`, and is not in the paragraphs. In `pieces`, each paragraph says what is bold, italic, a link, an image or the call of a note.

## Change it

```js example
import { readFileSync, writeFileSync } from 'node:fs';
import { open } from '@pagehtml/document';

const file = open(readFileSync('book.page.html'));
const first = file.paragraphs.find((p) => !p.heading);
file.replace(first.id, 'draft', 'final');
file.insertAfter(first.id, 'One more paragraph.');
if (!file.locked.length) writeFileSync('book-2.html', file.save());
```

All the rest of the file stays, also what this package does not know. With no change, `save()` gives the file exactly as it was. A file that does not say its edition is for reading only: `locked` says why, and after a change `save()` throws `LockedError`.

A PageHTML file has a viewer embedded in it, a program that shows its pages. `save()` gives a changed file without it, since its pages are no longer right: what you get is the content, and [`embed`](#make-it-a-file) makes a file of it again. `renderer` says that there was one.

## Write a new one

```js example
import { writeFileSync } from 'node:fs';
import { write } from '@pagehtml/document';

writeFileSync('new.html', write({
  title: 'On Old Maps',
  language: 'en',
  page: { size: 'A5', margin: '18mm', numbers: true },
  blocks: [
    { heading: 1, text: 'On Old Maps' },
    { text: ['A map is an ', { text: 'argument', italic: true }, ', not a photograph.', { note: 'So says a teacher of mine.' }] },
    { list: 'numbered', items: ['The scale.', 'The north.', 'The date.'] },
    { table: [['Map', 'Year'], ['The first', '1482']], head: 1, caption: 'Two maps' },
  ],
}));
```

What comes out is valid content, or `write` throws `InvalidError` with what is not. Footnotes are numbered by their place.

To have the same lines everywhere, put the fonts in: `fonts: [{ family: 'Body', data: readFileSync('body.woff') }]`. Then every character has to be in one of them, and each has to allow being embedded. This is checked in WOFF and TrueType fonts. A WOFF2 font is put in without being checked.

## Make it a file

`save()` and `write` give the content. A PageHTML file is the content with a viewer embedded in it, and then any browser shows its pages. [@pagehtml/renderer](https://www.npmjs.com/package/@pagehtml/renderer) does it:

```js
import { readFileSync, writeFileSync } from 'node:fs';
import { embed } from '@pagehtml/renderer';

writeFileSync('new.page.html', embed(readFileSync('new.html')));
```

## Check a file

```js example
import { readFileSync } from 'node:fs';
import { check } from '@pagehtml/document';

const { valid, findings } = check(readFileSync('book.page.html'), { sealed: true });
console.log(valid);
for (const f of findings) console.log(f.line, f.column, f.level, f.rule, f.what);
```

A file with no renderer in it is not valid. For content alone, ask for `{ content: true }`. A font in WOFF2 is not read, and is listed in `unread`: `valid` then says nothing of its characters. It is the same check as [@pagehtml/check](https://pagehtml.org/check/), which is also a command.

## What it does not do

- It makes no pages, so it does not know on which page a text is.
- `write` makes documents of the core alone. What belongs to a module, such as columns or equations, `open` reads and keeps, and `write` does not make.
- In a table whose foot is written before its rows, the text of the foot comes after them.
- `replace` puts in plain text. It cannot make a word bold.

## Licence

Apache License 2.0. The notices of what is inside it are in `THIRD-PARTY-NOTICES.txt`.
