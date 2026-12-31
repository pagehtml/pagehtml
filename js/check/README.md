# @pagehtml/check

Checks a [PageHTML](https://pagehtml.org) file, or its content alone, against edition 1 of the standard. For every fault it says which rule is broken, and the line and the column.

```sh
npx @pagehtml/check book.page.html
```

```
book.page.html:12:4: error: href="javascript:go()" [link-target]
book.page.html: not valid
```

The address of a rule is `https://pagehtml.org/1/core/#` and its name. A rule of a module is told as `[layout:caption-side]`, and is at `https://pagehtml.org/1/layout/#caption-side`.

| Option | |
|---|---|
| `--content` | For content with no renderer in it yet. Without this option, a file with no renderer is not valid |
| `--sealed` | For a file that goes to others: every letter must be in a font inside the file |
| `--json` | One JSON document for all files |
| `--quiet` | Errors only, no advice |

The exit code is 0 when every file is valid, 1 when one is not, and 2 when one could not be read.

## In a program

```js
import { check } from '@pagehtml/check';

const { valid, findings } = check(html); // or check(html, { content: true })
for (const f of findings) console.log(f.line, f.column, f.level, f.rule, f.what);
```

It works in Node and in a browser. It opens no file and no connection, and has no dependencies to install.

## Licence

Apache License 2.0. The notices of what is inside it are in `THIRD-PARTY-NOTICES.txt`.

## What it does not check

- Rules that only a person can judge, such as whether a text for an image says what the image shows. `untested` in the report lists the rules that were not checked.
- How the pages look. It checks the file, and not a program that shows it.
- Fonts in WOFF2 are read by the command. `check` in a program, in Node.js or in a browser, does not unpack them and lists them in `unread`. `valid` then says nothing of the characters in them.
