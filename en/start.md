# PageHTML in five minutes

PageHTML is a document with pages, in one HTML file. If you can write HTML, you can already write it. You write the content of the document, and one command embeds the PageHTML viewer, the program that shows its pages. This page is enough to make a valid file. All the rules are in [the core](core.md) and in [its modules](core.md#24-modules).

## Write the content

Copy this, change the text, and save it as `first.html`.

```html valid
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="pagehtml" content="1">
  <title>A first document</title>
  <style>
    html { line-height: 1.4; font-kerning: none; }
    body { margin: 0; }
    img { max-width: 100%; }
    @page { size: A5; margin: 18mm; @bottom-center { content: counter(page); } }
    h1 { break-after: avoid; }
  </style>
</head>
<body>
  <h1 id="start">A first document</h1>
  <p>Text with a note.<a href="#n1" role="doc-noteref"><sup>1</sup></a></p>
  <aside role="doc-footnote" id="n1"><p><sup>1</sup> The note, at the bottom of its page.</p></aside>
</body>
</html>
```

This is **PageHTML content**. A browser shows it as one long page, with the note after its paragraph.

## Make it a file

```sh
npx @pagehtml/renderer first.html first.page.html
```

`first.page.html` is a **PageHTML file**: the same content with the PageHTML viewer embedded in it. The core calls such a program a renderer. The content names no font, so the command embedded one too, Noto Serif. Open the file in a browser. The page is A5, the note is at the bottom of its page, and the page has a number. The file needs no network and no other program, so you can send it as it is.

## The parts of a document

| What you want | What to write |
|---|---|
| The size of the page and its margins | `@page { size: A4; margin: 20mm; }` |
| A page number at the bottom | `@bottom-center { content: counter(page); }` inside `@page` |
| A chapter that starts a new page | `h1 { break-before: page; }` |
| A heading that stays with the text after it | `h2 { break-after: avoid; }` |
| A document from right to left | `<html lang="he" dir="rtl">` |
| An image | `<img src="data:image/png;base64,…" alt="What it shows">` |

A footnote is an `aside` with `role="doc-footnote"` and an `id`, right after the paragraph that calls it. The call is a link to it with `role="doc-noteref"`.

A page reference is a link with one more property. The number written in it is shown by programs that do not make pages:

```html valid-body
<p>See page <a href="#there" style="content: target-counter(attr(href url), page)">12</a>.</p>
<h2 id="there">There</h2>
```

## Four differences from a web page

1. **Everything is inside the file.** Fonts and images are `data:` URLs. There are no links to style sheets, fonts or images on a server.
2. **There is no script** in the content. The only one in the file is the viewer.
3. **The list is closed.** Only the elements, properties and values in [the core](core.md#5-styles) and in the modules may be used. `display: flex`, for example, is not in it.
4. **The line height is always written.** `line-height: normal` differs from browser to browser, so the file must give a number.

## Before you send it to others

Put the fonts in the content before you embed the viewer, so that the lines end in the same places for everyone. Embed a font only if its licence, and the font file itself, allow it.

```css
@font-face { font-family: Body; src: url(data:font/woff;base64,…) format("woff"); }
html { font-family: Body, serif; }
```

Then check the file. The checker names the broken rule and its line.
