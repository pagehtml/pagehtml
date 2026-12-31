# PageHTML from Pandoc

[Pandoc](https://pandoc.org) turns documents from one format into another. With this writer it makes [PageHTML](https://pagehtml.org) content from Markdown, Word, LaTeX, EPUB and everything else it reads.

```sh
pandoc book.md -t pagehtml.lua -o book.html
npx @pagehtml/renderer book.html book.page.html
```

The first command makes the content, and the second makes it a PageHTML file: it embeds the program that shows its pages in any browser.

The writer is one file, [pagehtml.lua](pagehtml.lua). Put it beside the document, or give its path after `-t`. It needs Pandoc 3.7.1 or later, and was tested with 3.15.

What the writer gives is one HTML document with its images inside and no script. It follows the core of PageHTML 1.

## A document

```markdown
---
title: A short book
author: Dana Levi
lang: en
papersize: a5
margin: 18mm
---

# The first chapter {#one}

Text with a note.^[It goes to the bottom of its page.]

See page [](#one){.pageref}.
```

Add `--toc` for a table of contents, with a reference to the page of each heading.

## Settings

Write them at the top of the document, or on the command line as `-M name=value`.

| Name | What it is | When it is not given |
|---|---|---|
| `title`, `subtitle`, `author`, `date`, `abstract` | The opening of the document | Nothing is written |
| `lang` | The language, such as `en` or `he` | `und`, which is "unknown" |
| `dir` | `rtl` or `ltr` | By the language |
| `papersize` | `a3` `a4` `a5` `a6` `b5` `letter`, or two lengths: `120mm 190mm` | `a4` |
| `margin` | One to four lengths, as in CSS | `20mm` |
| `margin-top` and the other sides | One length | As `margin` |
| `page-numbers` | `false` for none | At the bottom of each page |
| `fontsize` | A length | `11pt` |
| `linestretch` | The height of a line, as a number | `1.4` |
| `fonts` | Font files to put in the file. See below | None |
| `css` | A style sheet to add, also as `--css` | None |
| `toc-title` | A title above the contents | None |

These options of Pandoc work as well: `--toc`, `--toc-depth`, `--number-sections`, `--resource-path`, and `--top-level-division=chapter`, which starts each chapter on a new page.

## Fonts

Lines end in the same places on every computer only when the fonts are in the file. Give TrueType files (`.ttf`), one for each weight and style:

```yaml
fonts:
  - Body-Regular.ttf
  - Body-Bold.ttf
  - Body-Italic.ttf
  - file: Mono-Regular.ttf
    use: code
```

The weight and the style are read from the files. The fonts go in only if they cover every character of the document, and only if each allows it to be embedded in a document that can be edited. Otherwise the file is made with no fonts, and the writer says why and which characters are missing. The licence of a font is for you to check.

## Page references and page breaks

| To have | Write in Markdown |
|---|---|
| The number of a page | `[](#one){.pageref}` |
| A new page | `\newpage` on a line of its own |

Pandoc does not make pages, so the number is written as `?`. A program that makes pages by the standard shows the right one.

## What changes on the way

The core has a closed list of what a file may hold. For what is not in it, the writer keeps the words and Pandoc prints a warning.

| In the document | In the file |
|---|---|
| An equation | Text: `x² + α`, or its TeX where Pandoc cannot write it so |
| An image that is not PNG or JPEG, or that is not found | Its description, in brackets |
| Small capitals | Ordinary letters |
| A code block | A paragraph with ends of lines, and spaces that do not collapse. No colours |
| `(a)` or `1)` in a list | `a.` or `1.` |
| Raw HTML | Read again as a document, so its text and structure stay where the core has them. A tag inside a line is left out, and its text stays |
| A `style` attribute | Left out |
| `header-includes` | Left out |
| A link to `javascript:` | Its text |

`css` is put in as it is. It may break the list of the core, so check the file afterwards:

```sh
npx @pagehtml/check --content book.html
```

For PageHTML that you write yourself inside Markdown, use a raw block or run marked `{=pagehtml}`. It is not checked either.

The licence of the writer is the Apache License 2.0.
