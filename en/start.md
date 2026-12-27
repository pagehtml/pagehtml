# PageHTML in five minutes

PageHTML is a document with pages, in one HTML file. If you can write HTML, you can already write it. This page is enough to make a valid file. All the rules are in [the core](core.md) and in [its modules](core.md#24-modules).

## A whole file

Copy this, change the text, and save it as `first.page.html`. It opens in any browser.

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

A browser shows it as one long page, with the note after its paragraph. A program that makes pages by the standard gives it A5 pages, puts the note at the bottom of its page, and numbers the pages.

## The parts of a document

| To have | Write |
|---|---|
| The size of the page and its margins | `@page { size: A4; margin: 20mm; }` |
| A page number at the bottom | `@bottom-center { content: counter(page); }` inside `@page` |
| A chapter that starts a new page | `h1 { break-before: page; }` |
| A heading that stays with the text after it | `h2 { break-after: avoid; }` |
| A document from right to left | `<html lang="he" dir="rtl">` |
| An image | `<img src="data:image/png;base64,…" alt="What it shows">` |

A footnote is an `aside` with `role="doc-footnote"` and an `id`, right after the paragraph that calls it. The call is a link to it with `role="doc-noteref"`.

A reference to a page is a link with one more property. The number in it is what a reader shows when it does not make pages:

```html valid-body
<p>See page <a href="#there" style="content: target-counter(attr(href url), page)">12</a>.</p>
<h2 id="there">There</h2>
```

## Four things that are different from a web page

1. **Everything is inside the file.** Fonts and images are `data:` URLs. There are no links to style sheets, fonts or images on a server.
2. **There is no script** in the document.
3. **The list is closed.** Only the elements, properties and values in [the core](core.md#5-styles) and in the modules may be used. `display: flex`, for example, is not in it.
4. **Say the line height.** `line-height: normal` differs from browser to browser, so the file must give a number.

## Before you send it to others

Put the fonts in the file, so that the lines end in the same places for everyone. Embed a font only if its licence and the file of the font allow it.

```css
@font-face { font-family: Body; src: url(data:font/woff;base64,…) format("woff"); }
html { font-family: Body, serif; }
```

Then check the file. The checker says which rule is broken, and in which line.
