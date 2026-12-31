# PageHTML 1: Core

**Edition 1, draft for comments, 31 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides. Translations explain it.

## Abstract

PageHTML is a document with pages, in one HTML file that shows itself. A browser that runs scripts shows its pages, with no other program and no network. The file can go on being edited, and it can be printed.

A PageHTML file has two parts. The **content** is the document: HTML and CSS with a closed list of elements, attributes and properties, all of its resources inside it, and rules for how its text becomes pages. The **renderer** is a program inside the file that shows the content as pages. This document defines the **core**: what every program that reads or writes PageHTML supports. Everything else is in optional [modules](#modules).

## Contents

<!-- generated: contents -->
- [1. Introduction](#1-introduction)
- [2. Conformance](#2-conformance)
- [3. The file](#3-the-file)
- [4. Elements and attributes](#4-elements-and-attributes)
- [5. Styles](#5-styles)
- [6. From text to lines](#6-from-text-to-lines)
- [7. From lines to pages](#7-from-lines-to-pages)
- [8. Fonts](#8-fonts)
- [9. Saving a file again](#9-saving-a-file-again)
- [10. Accessibility](#10-accessibility)
- [11. Languages and scripts](#11-languages-and-scripts)
- [12. Security and privacy](#12-security-and-privacy)
- [Appendix A. Rules by role](#appendix-a-rules-by-role)
- [Appendix B. Names of the modules](#appendix-b-names-of-the-modules)
- [Appendix C. Standards this document relies on](#appendix-c-standards-this-document-relies-on)
<!-- /generated -->

## 1. Introduction

### 1.1 Principles

1. **What a standard already has is used as it is.** PageHTML adds a name only for what HTML, CSS and ARIA do not have.
2. **A file shows its own pages.** All that a browser needs for them is inside the file.
3. **The content can always be read:** where scripts do not run, with no network, and by a program that knows none of the modules.
4. **A valid file stays valid,** with the same meaning.
5. **A rule that cannot be tested is not a rule.**

### 1.2 Content and file

| Term | What it is |
|---|---|
| **PageHTML content** | The document itself: its text, styles, images and fonts, in one HTML document |
| **Renderer** | A program that shows the content as pages in a browser |
| **PageHTML file** | Content with a renderer embedded in it |

Content is what a person or a program writes. A file is what is given to a reader. Embedding the renderer changes nothing in the content: it adds [one element](#33-the-renderer-part) at the end of the `body`. Any program can embed a renderer, and any renderer that keeps the rules of this document will do.

### 1.3 A first document

Complete valid content. A paginator gives it A5 pages with a number at the bottom of each. Once a renderer is embedded in it, it is a PageHTML file, and a browser shows those pages. Where scripts do not run, the browser shows its text as one long page.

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

## 2. Conformance

### 2.1 Words of requirement

The key words MUST, MUST NOT, REQUIRED, SHOULD, SHOULD NOT, RECOMMENDED, MAY and OPTIONAL are to be read as described in [RFC 2119](https://www.rfc-editor.org/rfc/rfc2119) and [RFC 8174](https://www.rfc-editor.org/rfc/rfc8174) when, and only when, they appear in all capitals.

Every rule has an identifier, such as **file-encoding**, and names the roles it binds. An identifier is never given to another rule. Checkers, tests and reports refer to rules by it, and its address is this document followed by `#` and the identifier. Examples, notes and text outside the rules explain, and bind no one.

### 2.2 Roles

A program can have one role or several.

| Role | What it promises |
|---|---|
| **Writer** | The files it makes are valid, or the content, when it makes content alone |
| **Reader** | All of the text, in its right order, with its links and notes |
| **Paginator** | Pages that follow the rules. Not the same pages as another paginator |
| **Editor** | What was not changed is kept, also where the editor does not know what it is |

A **checker** is a tool and not a role.

A **valid file** keeps every rule that binds writers. **Valid content** keeps all of them but one, **renderer-required**. In every other rule, "file" means content on its own as well.

<a id="claim-roles"></a>**claim-roles** · *writer, reader, paginator, editor* · A claim of conformance MUST name the edition, the roles, and the modules supported besides the core. For example: "PageHTML 1, reader and editor, core and `review`". A writer that makes content with no renderer MUST say so: "PageHTML 1, writer of content, core".

<a id="claim-pages"></a>**claim-pages** · *paginator* · A claim MUST NOT promise the same lines and pages as another program, except for one named version of one engine and for [sealed files](#font-sealed).

### 2.3 Closed list

<a id="list-closed"></a>**list-closed** · *writer* · A file MUST NOT contain an element, attribute, property, value, selector or at-rule that neither this document, nor a module, nor [section 2.5](#25-extensions-by-others) allows.

<a id="list-unknown"></a>**list-unknown** · *reader, paginator* · On meeting an element, attribute, property, value, selector or at-rule that it does not know, a program MUST go on, MUST show the text inside it, and SHOULD report it. The text inside a `script`, a `style` or a `template` is never text of the document. What is inside an element with `hidden` MUST be treated as [hidden text](#hidden-text), whether the element is known or not, unless the file gives the element another `display`, as in HTML. An [extension](#extension-name) is not something unknown, and is not reported. **renderer-damaged** is the one exception.

Knowing only part of a file is not a finding that the file is invalid. A name that belongs to a [module](#modules) and not to the core is permitted, and a program without that module treats it as unknown.

<a id="check-report"></a>**check-report** · *checker* · A checker MUST look at the source as well as at the parsed tree, since parsing repairs some faults. It MUST report separately a broken rule, a recommendation not followed, and something it did not test. It MUST hold what it is given to be a file, unless it is asked to check content. For a broken rule it SHOULD give the identifier of the rule and the line and column.

### 2.4 Modules

<a id="modules"></a>The core stands alone. A module adds names and rules to it, has its own document and state, and never changes the meaning of the core.

<!-- generated: modules -->
| Module | Id | What is in it | State |
|---|---|---|---|
| [Layout](modules/layout.md) | `layout` | Columns, sections, running heads, text around images, boxes at a place, tabs, numbers in several levels | Draft |
| [Typography](modules/type.md) | `type` | How lines are chosen, justification, hyphenation, features of fonts, line grids, Arabic, Chinese and Japanese | Draft |
| [Styles](modules/styles.md) | `styles` | Styles with names, and themes | Draft |
| [Fields](modules/fields.md) | `fields` | Forms, dates, indexes, citations, calculation and merge | Experimental |
| [Review](modules/review.md) | `review` | Tracked changes and comments | Experimental |
| [Graphics](modules/graphics.md) | `graphics` | Equations, SVG, effects on images and letters | Experimental |
| [Scholarly](modules/scholarly.md) | `scholarly` | Several systems of notes, commentaries around a text, opening words | Experimental |
| [Print](modules/print.md) | `print` | Bleed, inks, an image over two pages | Experimental |
<!-- /generated -->

A module is stable once it has two independent implementations. The names of each module are listed in [Appendix B](#appendix-b-names-of-the-modules).

### 2.5 Extensions by others

<a id="extension-name"></a>**extension-name** · *writer* · Anyone MAY add a property named `--x-<body>-<name>`, or an attribute named `data-x-<body>-<name>` on any element of the body. Each of the two parts MUST start with a lowercase Latin letter, and MUST hold only lowercase Latin letters and digits. The name, and only the name, MAY also hold hyphens. For example, `data-x-acme-tone="warm"`. The first hyphen after `x-` ends the name of the body.

<a id="extension-harmless"></a>**extension-harmless** · *writer* · An extension MUST NOT change the meaning of anything in this document or in a module. The document MUST be whole and readable without it.

No module will ever be called `x`, so such a name never collides with a later edition.

## 3. The file

### 3.1 One HTML document

<a id="file-html"></a>**file-html** · *writer* · A file MUST be one HTML document that starts with `<!DOCTYPE html>`, with no parse errors as [HTML defines them](https://html.spec.whatwg.org/multipage/parsing.html#parse-errors). End tags that HTML lets a writer omit MAY be omitted. Comments of HTML and of CSS MAY be anywhere but in the renderer part.

<a id="file-parse"></a>**file-parse** · *reader, paginator, editor* · A program MUST build the tree by the parsing rules of HTML, including their recovery from errors.

<a id="file-encoding"></a>**file-encoding** · *writer* · The file MUST be in UTF-8, and its `head` MUST contain `<meta charset="utf-8">`.

<a id="file-edition"></a>**file-edition** · *writer* · The `head` MUST contain exactly one `<meta name="pagehtml" content="1">`. The value is the number of the edition: digits `0` to `9`, with no sign, no space and no leading zero. It is above 0.

<a id="file-meta"></a>**file-meta** · *writer* · In the core, a `meta` MUST be the one with `charset`, the one named `pagehtml`, or one of these, each at most once: `description` and `keywords`, [as HTML defines them](https://html.spec.whatwg.org/multipage/semantics.html#standard-metadata-names), `pagehtml-subject`, and `pagehtml-category`. The `content` of the last two is a short text: what the document is about, and the kind of document it is. These four are never shown on a page.

<a id="file-lang"></a>**file-lang** · *writer* · The `html` element MUST have a `lang` that is not empty. Language decides the shapes of letters and digits, and so the length of lines.

<a id="file-title"></a>**file-title** · *writer* · The `head` SHOULD contain a `title` that names the document.

<a id="file-style"></a>**file-style** · *writer* · All CSS MUST be in `style` elements in the `head` and in `style` attributes. A file MUST NOT use a style sheet from outside it, nor `@import`.

<a id="file-self-contained"></a>**file-self-contained** · *writer* · Fonts and images MUST be inside the file, as `data:` URLs. A file MUST NOT need anything from a network or from the disk in order to be shown.

<a id="file-no-script"></a>**file-no-script** · *writer* · The content MUST NOT contain a `script` element, an attribute that holds a script (`onclick` and the like), or a link to `javascript:`. The only place for a script is the [renderer part](#33-the-renderer-part).

<a id="file-name"></a>**file-name** · *writer* · The name of the file SHOULD end in `.html`.

<a id="file-name-read"></a>**file-name-read** · *reader, paginator, editor* · A program MUST NOT decide what a file is by its name.

### 3.2 Which edition a file is

<a id="edition-all"></a>**edition-all** · *reader, paginator, editor* · A program MUST look at every `meta` in the `head` whose `name` is `pagehtml`, compared with no regard to the case of ASCII letters, and act on this table. One outside the `head` is an error, and says nothing of the edition.

| What the head has | What to do |
|---|---|
| One valid declaration | Read the file as that edition |
| A valid number higher than the program knows | Say so, and read what can be read. Keep the number. Saving is allowed only where [section 9](#9-saving-a-file-again) can be kept |
| Several valid declarations of one number | Read by that number, and report the error |
| None, any that is not valid, or two numbers | The edition is unknown. Report it, and show the content for reading only. Do not write over the file |

<a id="edition-promise"></a>The number goes up only when the meaning of an existing file changes, and the aim is that it never does. An addition that leaves existing files as they were needs no new number. A feature that turns out badly is marked "not recommended", and is not removed.

### 3.3 The renderer part

The renderer is the last element of the `body`. It is part of the file, and not of the content.

<a id="renderer-required"></a>**renderer-required** · *writer* · A file MUST have a renderer part, with a program in it that shows the content as pages in a browser. What has none is [content](#12-content-and-file), and a writer MUST NOT call it a PageHTML file.

<a id="renderer-element"></a>**renderer-element** · *writer* · The renderer part MUST be a single `<div hidden data-pagehtml-renderer>` that is the last child of `body`, followed by white space at the most. It MUST contain only `script` elements and white space, and at least one `script`. No other element of the core has `hidden`.

<a id="renderer-skip"></a>**renderer-skip** · *reader, paginator, editor* · A program MUST leave the renderer part out of the content. It MUST NOT run the scripts of the part in order to read the content. What is in the scripts is the matter of whoever wrote them. A program that reads files MUST read content with no renderer part in the same way.

<a id="renderer-offline"></a>**renderer-offline** · *writer* · The scripts of the part MUST NOT ask for a network, for files or for storage.

<a id="renderer-damaged"></a>**renderer-damaged** · *reader, paginator, editor* · When the part holds text or an element other than `script`, that text or element belongs to the document, although it is inside a `hidden` element. A program MUST show it and report the error. The same holds when there are two parts, when the part is not a child of `body`, and when content follows it. This is what is left when an end tag is lost, and no paragraph may vanish because of it. It MUST NOT run code from such a part, and an editor MUST NOT remove or replace the part without keeping what is in it.

<a id="renderer-replace"></a>**renderer-replace** · *editor* · An editor MAY put another part in the place of a valid one, as a whole. It MUST NOT add a second. When it saves with no part, what it saves is content and no longer a file, and it MUST say so.

<a id="renderer-not-run"></a>**renderer-not-run** · *writer* · In a browser that runs no scripts, a file MUST show all the text of its content, in the order of the content. Two things MAY be missing there: text that is not on the pages either, such as [hidden text](#hidden-text), and text that stands in the margins of the pages. A file MUST NOT leave it to its renderer to uncover text.

So a preview of mail that blocks scripts shows the document as one continuous text, with its fonts, colors and tables. Only what the renderer adds is not there: the pages, their numbers and running heads, and notes at the bottom of the page. The notes themselves are in the text.

## 4. Elements and attributes

### 4.1 Blocks

<!-- names: elements body -->

| Element | What it is |
|---|---|
| `p`, `div` | A paragraph, a container |
| `h1`, `h2`, `h3`, `h4`, `h5`, `h6` | Headings |
| `ul`, `ol`, `li` | Lists, also one inside another |
| `blockquote` | A quotation |
| `section`, `article`, `header`, `footer`, `main`, `nav`, `aside` | Containers |
| `table`, `caption`, `colgroup`, `col`, `thead`, `tbody`, `tfoot`, `tr`, `td`, `th` | A table |
| `figure`, `figcaption` | A figure and its caption |

### 4.2 Inside a line

| Element | What it is |
|---|---|
| `span` | A run of text, with a `class`, `style`, `lang` or `dir` |
| `strong`, `b` | Bold |
| `em`, `i` | Italic |
| `u`, `s` | Underlined, struck through |
| `sub`, `sup` | Lowered, raised |
| `mark` | Marked text |
| `br` | An end of a line inside a paragraph |
| `a` | A link, the target of a link, a call of a note, or a reference to a page |
| `img` | An image |

<!-- /names -->

The root is `html`, with `head` and `body`. The `head` holds only `meta`, `title` and `style`.

<a id="element-display"></a>**element-display** · *reader, paginator* · Whether an element is a block or part of a line MUST be decided by its `display`, not by its name. Where a block holds both text and blocks, the text before and after each inner block MUST be treated as an anonymous block, as in CSS. Each block or anonymous block with text in it is a paragraph of what a reader gives. A note in the middle of a text parts it in the same way.

<a id="element-li"></a>**element-li** · *writer* · An `li` MUST be a child of `ol` or `ul`.

<a id="element-heading"></a>**element-heading** · *writer* · A heading of the document SHOULD be an `h1` to `h6`, by its level, and not only a paragraph that looks like one.

### 4.3 Attributes

<!-- generated: attributes -->
| Attribute | On | Values |
|---|---|---|
| `dir` | any element | `rtl \| ltr` |
| `data-pagehtml-renderer` | `div` |  |
| `lang` | any element |  |
| `class` | any element |  |
| `style` | any element |  |
| `id` | any element |  |
| `charset` | `meta` |  |
| `name` | `meta` |  |
| `content` | `meta` |  |
| `href` | `a` | `<link>` |
| `src` | `img` |  |
| `alt` | `img` |  |
| `width` | `img` | `<pixels>` |
| `height` | `img` | `<pixels>` |
| `colspan` | `td` `th` | `<count [1,∞]>` |
| `rowspan` | `td` `th` | `<count>` |
| `span` | `col` `colgroup` | `<count [1,∞]>` |
| `start` | `ol` | `<integer>` |
| `value` | `li` | `<integer>` |
| `role` | `aside` `section` `div` `a` `span` |  |
| `data-pagehtml-block` | `p` `h1` `h2` `h3` `h4` `h5` `h6` `li` `tr` `td` `th` `div` `caption` `figcaption` `figure` `aside` `blockquote` `section` `article` `header` `footer` `main` `nav` |  |
<!-- /generated -->

<a id="attr-id"></a>**attr-id** · *writer* · An `id` MUST NOT be empty, MUST NOT contain white space, and MUST be used once in a file.

<a id="attr-lang"></a>**attr-lang** · *writer* · Text in another language than the text around it SHOULD be in an element with its `lang`. Text of the other direction SHOULD be in a block or a run with its `dir`.

<a id="attr-alt"></a>**attr-alt** · *writer* · An `img` SHOULD have an `alt` that says what the image says. For an image that only decorates it is empty.

<a id="attr-role"></a>**attr-role** · *writer* · In the core, `role` MUST be `doc-footnote` on an `aside` or `doc-noteref` on an `a`.

### 4.4 Links

<a id="link-target"></a>**link-target** · *writer* · The `href` of an `a` MUST NOT start with `javascript:`, `vbscript:` or `data:`. One that starts with `#` SHOULD name an `id` in the file. An address is judged as HTML reads it: without the tabs and ends of lines that are anywhere in it, and without the white space and control characters at its two ends.

<a id="link-open"></a>**link-open** · *reader* · A reader that opens links MUST open only `http:`, `https:`, `mailto:`, `tel:` and places in the file, which are `#` and an `id` that the file has, as written or with its escapes (`%D7%90`) decoded. Any other address it MUST show as plain text. It reads the address as in **link-target**.

### 4.5 The lasting name of a paragraph

<a id="block-id-value"></a>**block-id-value** · *writer* · `data-pagehtml-block` MAY say which paragraph this is, from one version of a file to the next. Its value MUST be eight hexadecimal digits, more than `00000000` and less than `80000000`, and MUST be used once in a file. The order of values means nothing. It is not a target for links: that is what `id` is for.

<a id="block-id-place"></a>**block-id-place** · *writer* · It MUST stand on the element that holds the text directly, or on a `tr`. On an element that holds blocks as well, it is of the first text that is directly in the element.

<a id="block-id-twice"></a>**block-id-twice** · *reader, editor* · A value that **block-id-value** does not allow is read as none. Letters of either case are the same digit. Where a value is there twice, the first MUST be taken, and the others read as if they had none.

<a id="block-id-keep"></a>**block-id-keep** · *editor* · An editor MUST keep the values there are. When a paragraph is split, the part with the start of its text keeps the value. When two are joined, the value of the one that comes first stays, and an `id` that something points to MUST be kept as well. A paragraph that is moved keeps its value. A copy MUST NOT have the value of its source.

<a id="block-id-give"></a>**block-id-give** · *editor* · An editor that saves a file SHOULD give a value to each paragraph and each row that has none.

## 5. Styles

### 5.1 Selectors and rules

<a id="css-selectors"></a>**css-selectors** · *writer* · A selector MUST be made only of these: a type, `*`, `.class`, `#id`, an attribute (`[a]`, `=`, `*=`, `^=`, `$=`, `~=`, `|=`), `:first-child`, `:last-child`, `:nth-child()` with a number, `odd`, `even` or `an+b`, and `:not()` of one simple selector. They MAY be joined by a space, `>`, `+` and `~`. The name of a class can be in any script. A rule MAY have several selectors, with commas between them.

<a id="css-at-rules"></a>**css-at-rules** · *writer* · The at-rules of the core are `@page`, with the margin boxes of [section 7.5](#75-margin-boxes) in it, and `@font-face`. A file MUST NOT have `@import`, or a `@media` other than `@media print`, which is of the module `print`: it is for programs that print a file as an ordinary page, and a program without that module passes over it and all that is in it.

<a id="css-cascade"></a>**css-cascade** · *reader, paginator* · Declarations MUST be resolved as in [CSS Cascade](https://www.w3.org/TR/2022/CR-css-cascade-5-20220113/#cascade-sort): importance, then the `style` attribute, then specificity, then order. A reader has to do so for `display`, where any value but `none` shows the text, also one that it does not know. Of a rule with several selectors, those that a program knows MUST count also when it does not know the others. An at-rule that it does not know is passed over with all that is in it. The first style sheet is that of HTML, for the elements of the core.

<a id="css-no-defaults"></a>**css-no-defaults** · *paginator* · A paginator MUST NOT have initial values of its own for a property of CSS. The only exceptions are those that this document names: **css-first-sheet**, **css-line-height-missing**, **css-font-size** and **page-size**. A file says what it wants, and so looks the same to everyone who reads it.

<a id="css-first-sheet"></a>**css-first-sheet** · *paginator* · The first style sheet MUST be that of HTML for the elements of the core, with two differences: `tr { break-inside: avoid }`, and `ul { list-style-type: disc }` for a list inside a list too. So `body` has margins of 8px unless the file says otherwise.

<a id="css-line-height"></a>**css-line-height** · *writer* · A `line-height` written in the file MUST reach all of its text, including the text of margin boxes. The value `normal` MUST NOT be what any text comes to, since each browser computes it in its own way. The `font` shorthand with no line height sets it back to `normal`.

<a id="css-line-height-missing"></a>**css-line-height-missing** · *paginator* · For text that no `line-height` reaches, a paginator MUST use 1.2, and report it.

<a id="css-font-size"></a>**css-font-size** · *paginator* · Text that no `font-size` reaches MUST be 16px.

<a id="css-kerning"></a>**css-kerning** · *writer* · A file SHOULD say `font-kerning`, since with `auto` each program decides for itself.

This opening of a style sheet is RECOMMENDED for most documents: `html { font-kerning: none; line-height: 1.2; } body { margin: 0; } img { max-width: 100%; }`. Without the second rule, `body` has the margins of [css-first-sheet](#css-first-sheet), inside those of the page.

In a file with notes, `a[role="doc-noteref"] { unicode-bidi: isolate; }` is RECOMMENDED too. It changes nothing for a paginator ([bidi-note](#bidi-note)), and tells a browser that opens the file as it is to keep the same order.

### 5.2 Values

<a id="css-values"></a>**css-values** · *writer* · A property MUST have a value that the table in [section 5.3](#53-properties), or the text of its [module](#24-modules), gives it, or `inherit`. `initial` and `unset` MUST NOT be used. `calc()` is allowed only where the table says so.

<a id="css-units"></a>**css-units** · *writer* · A length MUST be in `px`, `pt`, `pc`, `mm`, `cm`, `in`, `q`, `em` or `rem`, or be `0`. As in CSS, 1in is 96px.

<a id="css-logical"></a>**css-logical** · *paginator* · A logical side (`-inline-start`, `-inline-end`, `-block-start`, `-block-end`) of a margin, a padding or a border MUST be turned into a physical side by the direction of the element it is written on.

### 5.3 Properties

Initial values and inheritance are those of CSS. `[0,∞]` is a range, and `{1,2}` is how many times a value may be there.

<!-- generated: properties -->
| Property | Where, and its values |
|---|---|
| `font-family` | elements, `@page`, margin boxes, `@font-face`: `<families>` |
| `font-size` | elements, `@page`, margin boxes: `<length [0,∞]> \| <percentage [0,∞]> \| smaller \| larger` |
| `font-weight` | elements, `@page`, margin boxes: `<hundreds> \| normal \| bold \| bolder \| lighter`<br>`@font-face`: `<hundreds> \| normal \| bold` |
| `font-style` | elements, `@page`, margin boxes, `@font-face`: `normal \| italic` |
| `font-kerning` | elements, `@page`, margin boxes: `none \| auto \| normal` |
| `letter-spacing` | elements, `@page`, margin boxes: `normal \| <length>` |
| `line-height` | elements, `@page`, margin boxes: `<number [0,∞]> \| <length [0,∞]> \| <percentage [0,∞]>` |
| `color` | elements, `@page`, margin boxes: `<color>` |
| `unicode-bidi` | elements: `isolate` |
| `direction` | elements, `@page`, margin boxes: `rtl \| ltr` |
| `text-align` | elements, `@page`, margin boxes: `start \| end \| left \| right \| center \| justify` |
| `text-indent` | elements: `<length> \| <percentage>` |
| `background-color` | elements, `@page`: `<color>` |
| `text-decoration` | elements: `<decoration>` |
| `text-decoration-line` | elements: `<decoration-line>` |
| `vertical-align` | elements: `baseline \| sub \| super \| top \| middle \| bottom \| <length>`<br>margin boxes: `top \| middle \| bottom` |
| `border-spacing` | elements: `<length [0,∞]>{1,2}` |
| `border-collapse` | elements: `separate \| collapse` |
| `display` | elements: `block \| inline \| list-item \| none \| table \| table-row \| table-cell \| table-row-group \| table-header-group \| table-footer-group \| table-column \| table-column-group` |
| `list-style-type` | elements: `disc \| none \| <counter-style>` |
| `list-style-position` | elements: `inside \| outside` |
| `width` | elements: `auto \| <length [0,∞]> \| <percentage [0,∞]> \| <min-of-both>` |
| `max-width` | elements: `none \| <length [0,∞]> \| <percentage [0,∞]>` |
| `height` | elements: `auto \| <length [0,∞]> \| <percentage [0,∞]>` |
| `max-height` | elements: `none \| <length [0,∞]> \| <percentage [0,∞]>` |
| `table-layout` | elements: `auto \| fixed` |
| `break-before` | elements: `auto \| page \| left \| right \| recto \| verso` |
| `break-after` | elements: `auto \| avoid \| page` |
| `break-inside` | elements: `auto \| avoid` |
| `orphans` | elements: `<integer [1,∞]>` |
| `widows` | elements: `<integer [1,∞]>` |
| `content` | elements: `normal \| none \| <text-field>`<br>margin boxes: `normal \| none \| <margin-content>` |
| `margin-top` | elements: `auto \| <length> \| <percentage>`<br>`@page`: `<length>` |
| `padding-top` | elements: `<length [0,∞]> \| <percentage [0,∞]>`<br>margin boxes: `<length [0,∞]>` |
| `border-top-width` | elements: `thin \| medium \| thick \| <length [0,∞]>` |
| `border-top-style` | elements: `<line-style>` |
| `border-top-color` | elements: `<color>` |
| `margin-right` | elements: `auto \| <length> \| <percentage> \| <share-and-length>`<br>`@page`: `<length>` |
| `padding-right` | elements: `<length [0,∞]> \| <percentage [0,∞]>` |
| `border-right-width` | elements: `thin \| medium \| thick \| <length [0,∞]>` |
| `border-right-style` | elements: `<line-style>` |
| `border-right-color` | elements: `<color>` |
| `margin-bottom` | elements: `auto \| <length> \| <percentage>`<br>`@page`: `<length>` |
| `padding-bottom` | elements: `<length [0,∞]> \| <percentage [0,∞]>`<br>margin boxes: `<length [0,∞]>` |
| `border-bottom-width` | elements: `thin \| medium \| thick \| <length [0,∞]>` |
| `border-bottom-style` | elements: `<line-style>` |
| `border-bottom-color` | elements: `<color>` |
| `margin-left` | elements: `auto \| <length> \| <percentage> \| <share-and-length>`<br>`@page`: `<length>` |
| `padding-left` | elements: `<length [0,∞]> \| <percentage [0,∞]>` |
| `border-left-width` | elements: `thin \| medium \| thick \| <length [0,∞]>` |
| `border-left-style` | elements: `<line-style>` |
| `border-left-color` | elements: `<color>` |
| `size` | `@page`: `<page-size>` |
| `src` | `@font-face`: `<embedded-font>` |
| `size-adjust` | `@font-face`: `<positive-percentage>` |
| `unicode-range` | `@font-face`: `<unicode-ranges>` |
<!-- /generated -->

These shorthands are allowed, and stand for the properties above:

<!-- generated: shorthands -->
`margin`, `padding`, `margin-block`, `margin-inline`, `padding-block`, `padding-inline`, `font`, `list-style`, `border`, `border-block`, `border-inline`, `border-top`, `border-right`, `border-bottom`, `border-left`, `border-width`, `border-style`, `border-color`, `page-break-before`, `page-break-after`, `page-break-inside`
<!-- /generated -->

A logical side of a margin, a padding or a border, such as `margin-inline-start` or `border-block-end-width`, is allowed as well, with the values of the physical side. In the three `page-break-` shorthands `always` is `page`.

The types of the values:

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<length>` | `a number and a unit (px pt pc mm cm in q em rem), or 0` |
| `<percentage>` | `a number and %` |
| `<number>` | `a number` |
| `<integer>` | `a whole number` |
| `<count>` | `digits alone` |
| `<pixels>` | `digits, with a fraction or without` |
| `<color>` | `a name, #hex, rgb(), hsl(), transparent or currentcolor` |
| `<families>` | `families of fonts, with a comma between them` |
| `<hundreds>` | `100, 200 … 900` |
| `<positive-percentage>` | `a percentage above 0` |
| `<link>` | `any address but of javascript:, vbscript: and data:` |
| `<decoration>` | `none \| [ underline \|\| line-through ]` |
| `<decoration-line>` | `none \| [ underline \|\| line-through ]` |
| `<line-style>` | `solid \| double \| dotted \| dashed \| none \| hidden` |
| `<counter-style>` | `decimal \| hebrew \| lower-roman \| upper-roman \| lower-alpha \| upper-alpha \| lower-latin \| upper-latin` |
| `<min-of-both>` | `min(<length>, <percentage>)` |
| `<share-and-length>` | `calc(<percentage> ± <length>), on an img` |
| `<text-field>` | `target-counter(attr(href url), page), with a counter style or without, on an a` |
| `<page-size>` | `<length>{1,2} \| A3 \| A4 \| A5 \| A6 \| B5 \| letter, with portrait or landscape` |
| `<margin-content>` | `strings, counter(page) and counter(pages), with a counter style or without` |
| `<embedded-font>` | `url() of data:, with a format() after it or without` |
| `<unicode-ranges>` | `U+… with a comma between them` |
<!-- /generated -->

### 5.4 Where a property may be

<a id="css-place"></a>**css-place** · *writer* · These properties MUST be only on the elements named here:

| Property | On |
|---|---|
| `width` | `img`; `table` and `col` with `table-layout: fixed` |
| `height` | `img`; a `tr` that no cell of several rows passes through |
| `max-width`, `max-height` | `img` |
| `table-layout`, `border-spacing`, `border-collapse` | `table` |
| `border-*` | A block that holds text and no blocks, `td`, `th`, `img`; a `table` with `border-collapse: collapse` |
| `background-color` | A run of text, a block that holds text and no blocks, `td`, `th`, `@page` |
| `vertical-align` | `top`, `middle`, `bottom` and `baseline` on cells, rows and groups of rows. `baseline`, `sub`, `super` and a length on runs of text |
| `unicode-bidi` | The call of a note |

### 5.5 Hidden text

<a id="hidden-text"></a>**hidden-text** · *reader, paginator* · Text with `display: none` is hidden, with all that is inside. A reader MUST NOT give it as if it were shown. It MUST take no place on the page, and MUST NOT be counted in the numbers of a list.

<a id="hidden-kept"></a>**hidden-kept** · *reader, editor* · Hidden text is part of the file. An editor MUST keep it. A program that takes the text out of a file SHOULD say whether hidden text is in what it gives.

## 6. From text to lines

This section binds paginators, and [6.1](#61-white-space) readers too. Where it allows more than one result, a test asks whether the result is an allowed one.

### 6.1 White space

<a id="space-collapse"></a>**space-collapse** · *reader, paginator* · Spaces, tabs and ends of lines in a row MUST become one space. Spaces at the start and the end of a block MUST be removed.

<a id="space-br"></a>**space-br** · *reader, paginator* · A `br` MUST end the line. The last `br` of a block opens no line of its own. Of several `br` in a row at the end of a block, each but the last opens an empty line. A reader gives a `br` inside a text as an end of a line, with no space beside it, and MAY leave out a paragraph with no text. A block with nothing but a `br` is one empty line.

<a id="space-empty"></a>**space-empty** · *paginator* · An element with no text, no image and no `br` MUST take no place. An empty paragraph that is meant is written `<p><br></p>`. An empty `li` is still counted in the numbers of its list.

### 6.2 Where a line may end

<a id="break-uax14"></a>**break-uax14** · *paginator* · A line MUST end only at an opportunity of [Unicode line breaking, UAX #14](https://www.unicode.org/reports/tr14/tr14-55.html), with two additions: after a space, whatever follows it, and between two hyphens (U+002D). There is no opportunity between a hyphen and a digit after it.

<a id="break-dictionary"></a>**break-dictionary** · *paginator* · In Thai, Lao, Khmer and Burmese, lines end between words, by a dictionary. The dictionary is the paginator's, so lines may differ. It MUST NOT end a line before a sign of repetition or abbreviation, such as U+0E46 and U+0E2F.

<a id="break-soft-hyphen"></a>**break-soft-hyphen** · *paginator* · A line MAY end at a soft hyphen (U+00AD). A hyphen MUST then be drawn at its end, in the font of the letter before it: U+002D, the hyphen of the keyboard. A soft hyphen where the line does not end MUST have no width and draw nothing. The hyphen that is drawn MUST NOT be in text that is copied or searched.

<a id="break-image"></a>**break-image** · *paginator* · A line MAY end before an image and after it. This holds beside a no-break space too.

<a id="break-long-word"></a>**break-long-word** · *paginator* · A word that is wider than the line MUST be drawn whole, past the end of the line.

### 6.3 Which words are in a line

<a id="line-fill"></a>**line-fill** · *paginator* · In text that is not justified, each line MUST take all the words that fit at their own width. Spaces MUST NOT be made narrower for that.

<a id="line-justify"></a>**line-justify** · *paginator* · With `text-align: justify`, a paginator SHOULD choose the lines of a paragraph together, so that its spaces are as even as they can be, and MAY fill line after line instead. The way itself is chosen by a property of the module `type`.

<a id="line-shrink"></a>**line-shrink** · *paginator* · When the lines of a justified paragraph are chosen together, a space MAY be made narrower, down to two thirds of its width. When they are filled one after another, it MUST NOT.

<a id="line-stretch"></a>**line-stretch** · *paginator* · Once the lines are chosen, what is left of a justified line MUST be shared equally among its spaces, the no-break space (U+00A0) included, and given to nothing else. A line with no space stays as wide as it is. The last line of a block, and a line that ends in a `br`, MUST NOT be stretched. The text itself MUST NOT be changed.

### 6.4 Direction and script

<a id="bidi-uax9"></a>**bidi-uax9** · *paginator* · The order of characters in a line MUST follow [the Unicode bidirectional algorithm, UAX #9](https://www.unicode.org/reports/tr9/tr9-51.html). The direction of a block is its `direction`, and MUST NOT be guessed from its letters.

<a id="bidi-note"></a>**bidi-note** · *paginator* · The sign of a note is no part of the sentence. A call MUST be ordered as an isolate in the direction of its block, as with `unicode-bidi: isolate` in CSS, also when the file does not say so: it turns nothing around it, and its place is after what is before it. A number in the text that is no call keeps the order of [bidi-uax9](#bidi-uax9).

<a id="bidi-align"></a>**bidi-align** · *paginator* · `text-align: start` and `end` MUST follow the direction of the block. `left` and `right` are the physical sides.

<a id="script-common"></a>**script-common** · *paginator* · Digits and punctuation MUST be drawn in the script of the letter before them in the paragraph, also when it is on an earlier line. With no letter before them, it is the script of the letter after them, and in a paragraph with no letters it is that of its language.

<a id="script-separate"></a>**script-separate** · *paginator* · Text in two scripts MUST be shaped as two runs, also when one font has both. `lang` changes the shapes only of a script that its language is written in.

<a id="mark-alone"></a>**mark-alone** · *paginator* · A combining mark with no letter before it MUST take no width, and MUST be drawn with no dotted circle.

### 6.5 The size of a line

<a id="line-box"></a>**line-box** · *paginator* · The height of a line MUST be computed as in [CSS 2.1, section 10.8](https://www.w3.org/TR/2011/REC-CSS2-20110607/visudet.html#line-height): it holds the strut of the block and the box of each run, each with half of its leading. A run with `line-height: 0` does not make the line higher.

<a id="line-raised"></a>**line-raised** · *paginator* · `super` MUST raise by a third of the size of the text around it and 1px more, and `sub` MUST lower by a fifth of it and 1px more. A length raises by itself, and lowers when negative. What is inside a raised element is raised with it. Raised letters that go past the line make it higher.

<a id="letter-spacing"></a>**letter-spacing** · *paginator* · `letter-spacing` MUST be added after each letter together with its marks, after each space, digit and sign of punctuation, and after the last one of a line. It MUST NOT be added after a character with no width, such as a direction mark or a soft hyphen that is not drawn, nor after a mark with no letter. Letters that are spaced MUST NOT be joined into ligatures. Letters that connect to each other, as in Arabic and Syriac, stay connected and get no spacing.

<a id="space-no-kern"></a>**space-no-kern** · *paginator* · A space MUST NOT be kerned with the letters beside it.

### 6.6 Blocks

<a id="block-margins"></a>**block-margins** · *paginator* · Margins that meet MUST collapse into one: the largest of the positive ones and the lowest of the negative ones, added. Margins and paddings at the sides add up from container to container. The margins of the blocks in a cell stay inside the cell. The margins of a caption MUST NOT collapse with those of its table, which stand outside both.

<a id="block-padding-container"></a>**block-padding-container** · *paginator* · On an element that holds blocks, other than `td` and `th`, only the paddings at the sides count. Those above and below MUST take no place.

<a id="block-border"></a>**block-border** · *paginator* · A border and a padding MUST take place around the text of their block, and its background MUST be painted under all of them. Where a page cuts the block, that side MUST be open, with no border and no padding.

<a id="border-width"></a>**border-width** · *paginator* · A width of a border above 0 MUST be rounded down to whole pixels, and be 1px at the least. A width of 0 stays 0, and the width is 0 when the style is `none` or `hidden`. So 0.5pt is 1px and 1.5pt is 2px, on every screen.

### 6.7 Lists

<a id="list-marker"></a>**list-marker** · *paginator* · The marker of an `ol` item MUST be its number in the style of `list-style-type`, then a full stop. The marker of `disc` MUST be U+2022, from the font of the item. With `list-style-position: outside` the marker stands outside the block, on the side its line starts from, with one space between them, and takes no place in the line. With `inside`, the marker and one space MUST open the first line and take place in it. The number is written in its own direction, and the full stop and the space in the direction of the block.

<a id="list-number"></a>**list-number** · *paginator* · Numbers MUST start at the `start` of the `ol`, or at 1. A `value` on an `li` sets its number, and those after it go on from there. The styles, and the numbers that each can write, are those of [CSS Counter Styles 3](https://www.w3.org/TR/2021/CR-css-counter-styles-3-20210727/). A number that its style cannot write MUST be written as `decimal`.

### 6.8 Images

<a id="image-type"></a>**image-type** · *writer* · The `src` of an `img` MUST be a `data:` URL of `image/png` or `image/jpeg`. The module `graphics` adds `image/svg+xml`.

<a id="image-size"></a>**image-size** · *paginator* · The size of an image MUST be computed as CSS computes it for a replaced element. The attributes `width` and `height` are a hint in pixels, and any `width` or `height` of CSS comes before them. `max-width` and `max-height` are applied after that. The orientation written in a JPEG MUST be followed.

<a id="image-line"></a>**image-line** · *paginator* · An image is one character of its line. It MUST stand on the baseline, and make the line higher as needed.

<a id="image-wide"></a>**image-wide** · *paginator* · An image wider than its line MUST go past it, as in CSS. A file that wants it to be made smaller says `img { max-width: 100%; }`.

<a id="image-tall"></a>**image-tall** · *paginator* · An image higher than the page MUST be made smaller until its line fits, and keep its proportions.

<a id="image-bad"></a>**image-bad** · *reader, paginator, editor* · An image that cannot be decoded, or whose address names a type that **image-type** does not allow, MUST be reported, and takes no place. A reader SHOULD show its `alt`. An editor MUST keep its data.

## 7. From lines to pages

### 7.1 The page

<a id="page-size"></a>**page-size** · *paginator* · `size` is the size of the sheet. A file with no `size` has A4 pages. A file with no `@page` at all has A4 pages with margins of 25mm. The names are, in millimetres: A3 297×420, A4 210×297, A5 148×210, A6 105×148, B5 176×250, letter 215.9×279.4. They are read with no regard to case. One length is a square. When a side is 0, the page MUST be A4.

<a id="page-margin"></a>**page-margin** · *paginator* · In a file that has an `@page`, a side with no `margin` MUST have a margin of 0. In the margins, `em` and `rem` are of the font size of `html`. A margin that is not a length MUST be read as if it were not written.

<a id="page-selectors"></a>**page-selectors** · *writer* · In the core, `@page` MUST have no selector, or `:first`, `:left`, `:right`, or one of the sides together with `:first`. `size` MUST be only in an `@page` with no selector.

<a id="page-cascade"></a>**page-cascade** · *paginator* · A rule holds for a page when all of its selectors do. A declaration under `:first:left` or `:first:right` MUST win over one under `:first`, that over one under `:left` or `:right`, and that over one in a bare `@page`. Between equals the last in the file wins. A margin box inherits from its page, and the page from `html`.

<a id="page-width"></a>**page-width** · *writer* · The width of the text MUST be the same on all pages. Left and right pages MAY exchange their side margins, and MUST NOT change the sum of them. The height MAY differ.

<a id="page-width-broken"></a>**page-width-broken** · *paginator* · In a file that breaks **page-width**, the lines of all pages MUST have one width, and the paginator MUST report it. It is the width of a page for which `:first` does not hold, on the side that is the first by the direction of `html`.

<a id="page-side"></a>**page-side** · *paginator* · The direction of `html` decides which side the first page is: right in `ltr`, left in `rtl`. When the first block has a `break-before` that asks for a side, the first page MUST be on that side. After it the sides alternate.

<a id="page-background"></a>**page-background** · *paginator* · `background-color` in `@page` MUST paint the whole sheet, in print too.

### 7.2 Where a page ends

<a id="page-fill"></a>**page-fill** · *paginator* · A page MAY end between two blocks and between two lines of a block. A paginator MUST end it at the last place that breaks none of the rules `orphans`, `widows`, `break-after: avoid` and `break-inside: avoid`. On an element that holds blocks, `break-inside: avoid` holds everywhere inside it, between its blocks too.

<a id="page-relax"></a>**page-relax** · *paginator* · Where there is no such place, a place that breaks only `orphans` or `widows` MUST be taken before one that breaks an `avoid`. Among places of the same kind, the one that breaks fewer rules is taken, and among equals the last.

<a id="page-short-block"></a>**page-short-block** · *paginator* · A block with fewer lines than `orphans` and `widows` together MUST NOT be split, unless it does not fit on a page by itself. It moves whole to the next page.

<a id="page-forced"></a>**page-forced** · *paginator* · `break-before: page` and `break-after: page` MUST start a new page. Forced breaks that meet at one place are one break. An [empty element](#space-empty) makes no page of its own, and its forced break joins the next one. A forced break before the first block of the file MUST NOT make a page before it.

<a id="page-forced-side"></a>**page-forced-side** · *paginator* · `break-before: left` and `right` MUST start the block on a page of that side, with an empty page before it when needed. `recto` is right when `html` is `ltr` and left when it is `rtl`, and `verso` is the other side. Where breaks meet, a side wins over `page`, and the later side over the earlier. The empty page is counted, and has the margin boxes of any page.

<a id="page-margins"></a>**page-margins** · *paginator* · At a break that is not forced, the margins that meet there MUST be dropped. After a forced break, the top margin of the new block, and of the containers that open with it, stays.

<a id="page-tall-line"></a>**page-tall-line** · *paginator* · A line higher than the page MUST stand on a page by itself. Nothing of the document may be lost.

### 7.3 Tables

<a id="table-grid"></a>**table-grid** · *paginator* · The grid MUST be built by [the algorithm of HTML](https://html.spec.whatwg.org/multipage/tables.html#forming-a-table). `thead` comes first and `tfoot` last, wherever they are written. There is one difference: `rowspan="0"` reaches the end of the table, and not of the group of rows.

<a id="table-auto"></a>**table-auto** · *paginator* · Without `table-layout: fixed`, or with it and no `width`, the smallest width of a column is that of the widest part of its cells that cannot be broken, and its largest is that of their widest line with no breaks but the forced. A cell of several columns gives them what they lack, in proportion to their largest widths. The table MUST be as wide as the sum of the largest, but no wider than the place it has, and no narrower than the sum of the smallest. What is left above the smallest MUST be shared in proportion to the difference between the largest and the smallest of each column. Both widths of a cell include its paddings and borders at the sides. An image whose width is a percentage counts as 0 in the smallest. Where all the largest widths are 0, the columns share equally.

<a id="table-fixed"></a>**table-fixed** · *paginator* · With `table-layout: fixed` and a `width` that is not `auto`, the columns MUST be as `col` says, whatever the cells hold. A percentage on a `col` is of the width of the table less its `border-spacing`. Columns with no width share equally what is left. When all have one and there is room left, all grow in the same proportion. When they need more, the table is wider.

<a id="table-place"></a>**table-place** · *paginator* · A table MUST stand on the side its container starts from, with its columns in the direction of the table itself. `auto` margins on both sides centre it, and on one side push it to the other.

<a id="table-rows"></a>**table-rows** · *paginator* · A row MUST be as high as its highest cell, and at least its `height`. A cell of several rows that needs more gives the rest to the last of them.

<a id="table-borders"></a>**table-borders** · *paginator* · With `border-collapse: collapse`, two cells MUST have one line between them. `hidden` wins, then the wider line, then the style in the order `double`, `solid`, `dashed`, `dotted`, then the cell above or on the side the table starts from. The border of the `table` takes part in the lines around it. The whole width of a line MUST be in one cell: the one above, or the one on the side the table starts from.

<a id="table-borders-separate"></a>**table-borders-separate** · *paginator* · With `border-collapse: separate`, each border of a cell MUST take its width between the edge of the cell and its padding.

<a id="table-pages"></a>**table-pages** · *paginator* · A page MUST end between rows, and not inside a group: rows that a cell of several rows ties together. A row or a group that does not fit MUST move whole to the next page if it fits on one page. A row with `break-inside: auto` MUST be cut instead when at least one line of each of its cells stays, and a group only when all its rows say so. `thead` MUST NOT be cut.

<a id="table-row-tall"></a>**table-row-tall** · *paginator* · A row or a group that is higher than a page MUST be cut where the page ends, as if it were laid out on one long page. Each cell keeps on the page its lines that end above the cut. The rest starts on the next page from the highest line that is left, and the lines of every cell keep their places relative to it. A table inside a cell MUST NOT be cut, unless it is higher than a page itself. When every line of a row that may be cut, here or by [table-pages](#table-pages), fits on the page, and only the space under the last lines does not (padding, border or margin), the row MUST end where the page ends: its cells are closed there with their borders, and nothing of it goes on. A `height` of the row is not such a space.

<a id="table-head"></a>**table-head** · *paginator* · `thead` MUST be drawn again at the top of each page the table goes on in. `tfoot` is drawn once, at its end.

<a id="table-head-alone"></a>**table-head-alone** · *paginator* · A page MUST NOT end inside `thead`, or between it and what follows it. The table moves whole to the next page instead, unless there too nothing would stand under the `thead`. When the row or the group that follows is cut, by [table-pages](#table-pages) or [table-row-tall](#table-row-tall), its first part is enough. For [page-relax](#page-relax), an end at such a place breaks an `avoid`.

<a id="table-caption"></a>**table-caption** · *writer* · A `caption` MUST be the first child of its table.

<a id="table-caption-place"></a>**table-caption-place** · *paginator* · A caption MUST stand above its table, as wide as it, and on the same page as its first row.

### 7.4 Footnotes

```html valid-body
<p>The text.<a href="#f1" role="doc-noteref"><sup>1</sup></a></p>
<aside role="doc-footnote" id="f1"><p><sup>1</sup> The note.</p></aside>
```

<a id="note-element"></a>**note-element** · *writer* · A footnote MUST be an `aside` with `role="doc-footnote"` and an `id`. It holds blocks, or text as a `div` does. It SHOULD stand right after the block that first calls it, so that it is in its place when the file is read with no pages. When that block is an `li` or a cell, or is inside one, the note stands in the same `li` or cell, after the text. For a call in a `caption` or a `figcaption` it stands after the table or the figure.

<a id="note-call"></a>**note-call** · *writer* · A call MUST be an `a` whose `href` is `#` and the `id` of the note, and SHOULD have `role="doc-noteref"`. The number or sign of the note MUST be written in the file, in the call and at the start of the note. Every note SHOULD have a call. Any `a` that points to a note is a call of it, with the role or without.

<a id="note-reader"></a>**note-reader** · *reader* · A reader MUST give the text of a note apart from the text of the paragraph, and say which call it belongs to. The sign of the note stays in both texts, as written. A reader SHOULD report a note that has no call, and a call of a note that is not there. It MAY give a note with no call as a paragraph in its place. A reader that people read in SHOULD let them go from the call to the note and back to the same call.

<a id="note-place"></a>**note-place** · *paginator* · A note MUST start at the bottom of the page of its first call, in the order of the calls. A call inside a note is not counted. A note with no call stands where it is written, and a call to a note that is not in the file is plain text. Both MUST be reported.

<a id="note-area"></a>**note-area** · *paginator* · Above the notes of a page there MUST be 7.5pt, a line 0.5pt thick and a third of the width of the text, on the side the notes start from, and then 4pt.

<a id="note-fit"></a>**note-fit** · *paginator* · A line MUST be put on a page only if its notes fit there with the notes of the lines before it: all of them whole, but for the last, of which it is enough that its beginning fits. The beginning is up to the first place where the note may be split, which is at the end of a block, or inside one with `orphans` lines before and `widows` after.

<a id="note-split"></a>**note-split** · *paginator* · A note that does not fit MUST be split at the last place that the rules of a page end allow and that fits. When there is none, it MUST be split after the last line that fits. Its rest goes on at the bottom of the next page, an empty page included, before the notes that start there.

<a id="note-carried"></a>**note-carried** · *paginator* · Notes that go on from an earlier page MUST take all the room they need, up to the whole page but one line of text. When a note that starts on the page needs that room, it MUST get it, and the rest is split again. A page lower than one line of a note MUST take that line alone.

<a id="note-too-many"></a>**note-too-many** · *paginator* · Where the notes of one line do not fit together on any page, the beginning of the first is enough, and the others start at the first place there is. A line that calls a note MUST NOT follow it on that page.

### 7.5 Margin boxes

<a id="box-names"></a>**box-names** · *writer* · The margin boxes are `@top-left`, `@top-center`, `@top-right`, `@bottom-left`, `@bottom-center` and `@bottom-right`, inside `@page`. In the core their `content` MUST be `none` or `normal`, which leave the box empty, or strings, `counter(page)` and `counter(pages)`, one after the other.

<a id="box-place"></a>**box-place** · *paginator* · A box MUST have the height of its margin and the whole width of the text. Its text is aligned by its `text-align`, which is by default `left`, `center` or `right` as in its name, and by its `vertical-align`, by default `middle`. Text wider than that is broken into lines. A box with nothing in it is not drawn.

<a id="box-overlap"></a>**box-overlap** · *writer* · Since the boxes of one row share one width, two of them SHOULD NOT both have long text.

### 7.6 Page numbers

<a id="number-page"></a>**number-page** · *paginator* · `counter(page)` is the place of the page in the document, from 1, with the empty pages counted. `counter(pages)` is how many pages there are. Either MAY have a counter style, as in `counter(page, hebrew)`. It is written as in **list-number**, with no full stop.

<a id="number-reference"></a>**number-reference** · *writer, editor* · A reference to a page MUST be an `a` whose `href` is `#` and an `id` in the file, with `content: target-counter(attr(href url), page)`, with a counter style or with none. The text of the `a` MUST NOT be empty. A program that computed the pages MUST write there the number it found. One that did not SHOULD write `?` in a new reference, and say so.

```html valid-body
<p>See page <a href="#there" style="content: target-counter(attr(href url), page)">12</a>.</p>
<h2 id="there">There</h2>
```

<a id="number-stored"></a>**number-stored** · *reader* · A reader that does not compute pages MUST show the text of the `a`.

<a id="number-target"></a>**number-target** · *paginator* · A paginator MUST show the number of the page where the element with that `id` starts. For an element with nothing in it, that is where the next block starts. When there is no such element it MUST show the text of the `a`, and report it.

<a id="number-stable"></a>**number-stable** · *paginator* · A number that is wider than the one before it can move its own target. A paginator MUST check the numbers it shows against the pages that came out with them, and MUST stop after a limited number of rounds. If they do not settle, it MUST show the stored text of the references concerned and report it.

## 8. Fonts

<a id="font-embedded"></a>**font-embedded** · *writer* · The `src` of an `@font-face` MUST be a `data:` URL in Base64, of `font/woff2`, `font/woff` or `font/ttf`. It MUST NOT use `local()`.

<a id="font-formats"></a>**font-formats** · *paginator* · A paginator MUST decode all three.

<a id="font-sealed"></a>**font-sealed** · *writer* · A file in which every character that is drawn is covered by a font inside it is **sealed**. Only in a sealed file can the lines be the same everywhere. A file with no `@font-face` is valid and is **not sealed**. A program that makes files for others to receive MUST seal them. When it has no font for some character, it MUST say which, and MUST NOT call the file sealed.

<a id="font-sealed-say"></a>**font-sealed-say** · *paginator* · A paginator that lays out a file that is not sealed MUST say so. Nothing in the file marks it as sealed: it is found from the content.

<a id="font-coverage"></a>**font-coverage** · *writer* · In a file that has a font in it, the fonts MUST cover all that is drawn as text: the content, the marks on letters, and also what the paginator adds, such as the hyphen, the numbers of lists and pages, and the text of margin boxes. A space counts, and a character with no shape of its own, such as a direction mark, does not. The hyphen is that of **break-soft-hyphen**. For numbers it is enough to cover those that the document reaches. A writer that does not compute pages covers every sign that the style of the number can write up to 999.

<a id="font-choice"></a>**font-choice** · *paginator* · In a file with an `@font-face`, only the families that an `@font-face` declares count. Generic names, such as `serif`, and the fonts of the machine MUST be passed over. In a file with none, the fonts are the choice of the paginator. For each character, a paginator MUST go over the families of `font-family` in order. In a family it takes the faces of the style that is asked for, or of the other style when there are none. Among them it takes the weight nearest in number to the one asked for. Of two as near, it takes the lighter up to 500, and the heavier above it. This is a rule of PageHTML, and differs from CSS.

<a id="font-overlap"></a>**font-overlap** · *paginator* · Among faces of the same family, style and weight, a paginator MUST take the last declared one that has the character both in its `unicode-range` and in the font itself. When none has it, and **font-replace** does not help, it goes to the next family, and MUST NOT take another weight or style in this one. A character that no family has MUST be reported.

<a id="font-replace"></a>**font-replace** · *paginator* · Before it goes to the next family, a paginator MUST draw U+2011 with the U+2010 of the same font, and U+2000 to U+200A, U+202F and U+205F with the space of that font, at the width that the character states.

<a id="font-precomposed"></a>**font-precomposed** · *paginator* · A mark that no font has MUST be drawn, together with the letter before it, as the single character that Unicode has for both, where a font has that character.

<a id="font-synthesis"></a>**font-synthesis** · *paginator* · When italic is asked for and the face is upright, its letters MUST be drawn slanted, with the same widths. A face MUST NOT be made bolder than it is.

<a id="font-size-adjust"></a>**font-size-adjust** · *paginator* · `size-adjust` MUST scale the letters of its face with their ascent and descent, and MUST NOT change `line-height`.

<a id="font-permission"></a>**font-permission** · *writer* · A writer MUST NOT embed a font by itself unless its licence and its `fsType` allow it in a document that can be edited. Where `fsType` does not allow it, a writer MAY embed the font only after the person who makes the file has said, for that font, that they have a licence to pass it on in documents. Before that it MUST tell them that whoever gets the file gets the font too. It MUST NOT take this as said until they say it, and MUST NOT change the bits of the font. The bits of `fsType` in the `OS/2` table say:

| `fsType` | Embedding | A subset |
|---|---|---|
| `0x0000`, `0x0008` | Allowed | Allowed |
| `0x0002`, `0x0004` | Not allowed | Not allowed |
| `0x0100`, `0x0108` | The whole font only | Not allowed |
| `0x0102`, `0x0104`, and any with `0x0200` | Not allowed | Not allowed |

<a id="font-permission-unknown"></a>**font-permission-unknown** · *writer* · In versions 0 and 1 of the table, bits 4 to 15 are not counted. In versions 0 to 2, when more than one of bits 1 to 3 is set, the one that allows the most counts: `0x000C` allows. From version 3 this is a contradiction. A bit that is counted and is not in the table above is reserved. When the table is missing, cannot be read, contradicts itself or has a reserved bit, a writer MUST NOT take that for permission, and the person may say it as in **font-permission**. The file does not say whether they did, so a checker MUST report such a font and MUST NOT call the file invalid for it.

<a id="font-substitute"></a>**font-substitute** · *writer* · Where a font may not be embedded, and nobody has said that they have a licence for it, a writer MUST put in its place one that may be and that covers the characters, and MUST say so.

## 9. Saving a file again

An editor is measured by what it leaves alone.

<a id="save-open"></a>**save-open** · *editor* · Opening a file MUST NOT change it.

<a id="save-unknown"></a>**save-unknown** · *editor* · What an editor does not know MUST be kept: names, attributes, values, what is inside, its place in the text, and its ties to an `id`. In a style sheet, the order of the rules and of the declarations MUST be kept too, with those that are there twice. [Extensions](#25-extensions-by-others) and the names of modules are kept in this way.

<a id="save-same"></a>**save-same** · *editor* · Two files are the same document when their trees are the same, apart from the change that was asked for, values of `data-pagehtml-block` that were added, and the renderer part. The kind of quotation marks and the way a character is escaped MAY change. A font or an image MUST have the same bytes once decoded.

<a id="save-refuse"></a>**save-refuse** · *editor* · When an editor cannot keep something, or would have to remove something that is not allowed, it MUST NOT write over the file. It MAY offer to make a new file, and MUST then say what is lost.

<a id="save-edition"></a>**save-edition** · *editor* · An editor MUST NOT lower the number of the edition, and MUST NOT raise it without carrying over the meaning of the file.

## 10. Accessibility

<a id="access-order"></a>**access-order** · *reader, paginator* · The order of reading is the order of the content in the file, whatever its place on the page. A program MUST NOT give it in another order.

<a id="access-structure"></a>**access-structure** · *writer* · Headings, lists, tables and quotations SHOULD be written with their elements. The cells that head a table SHOULD be `th`.

<a id="access-paginator"></a>**access-paginator** · *paginator* · A paginator that shows pages on a screen MUST give assistive technology the text once, in the order of the file, with its headings, lists, tables, links, `alt` texts and languages. Text that a page adds, such as a number or a drawn hyphen, MUST NOT be read as part of a paragraph.

<a id="access-pages-off"></a>**access-pages-off** · *reader* · Since the file is ordinary HTML, it can be read with no pages, with larger letters and in other colours. A program SHOULD offer that, and MUST NOT write the preferences of the one who reads into the file.

Validity under this document does not by itself make a document accessible: whether an `alt` says the right thing is for people to judge.

## 11. Languages and scripts

The format is meant for every script. What each rule relies on:

| Subject | Rules |
|---|---|
| Direction, and text of two directions | [bidi-uax9](#bidi-uax9), [bidi-align](#bidi-align), [css-logical](#css-logical), [page-side](#page-side) |
| The language of the text | [file-lang](#file-lang), [attr-lang](#attr-lang), [script-separate](#script-separate) |
| Vowel points, cantillation and other marks | [mark-alone](#mark-alone), [letter-spacing](#letter-spacing), [font-coverage](#font-coverage) |
| Scripts whose letters connect | [letter-spacing](#letter-spacing) |
| Scripts with no spaces between words | [break-dictionary](#break-dictionary) |
| Numbers in other systems | [number-page](#number-page), [list-marker](#list-marker) |

Vertical text, ruby, emphasis marks and the spacing of Chinese and Japanese are in the modules `layout` and `type`.

## 12. Security and privacy

<a id="secure-no-run"></a>**secure-no-run** · *reader, paginator, editor* · A program MUST read a file without running any code in it, and without loading anything from outside it. That a script is inside a renderer part says nothing of whether it can be trusted.

<a id="secure-own-renderer"></a>**secure-own-renderer** · *paginator* · A program with a paginator of its own SHOULD show the file with it, and not with the one in the file.

<a id="secure-limits"></a>**secure-limits** · *reader, paginator, editor* · Files come from strangers. A program SHOULD limit the size, the depth and the number of what it decodes, and report a file that goes past its limits. It MUST NOT fail silently.

<a id="privacy-no-trace"></a>**privacy-no-trace** · *writer* · A writer SHOULD NOT put in a file what its author does not see and did not ask for, such as the name of the user or a path on the disk. When it keeps hidden text, it SHOULD let the author know that it is there.

A browser runs the scripts of any HTML file it opens, and so of a file that claims to be PageHTML and is not. The renderer in a file is code from whoever made the file. A service that receives files from strangers can show them with a renderer of its own ([secure-own-renderer](#secure-own-renderer)), and refuse or replace the one in the file ([renderer-replace](#renderer-replace)).

## Appendix A. Rules by role

<!-- generated: rules -->
**Writer** (51): [claim-roles](#claim-roles), [list-closed](#list-closed), [extension-name](#extension-name), [extension-harmless](#extension-harmless), [file-html](#file-html), [file-encoding](#file-encoding), [file-edition](#file-edition), [file-meta](#file-meta), [file-lang](#file-lang), [file-title](#file-title), [file-style](#file-style), [file-self-contained](#file-self-contained), [file-no-script](#file-no-script), [file-name](#file-name), [renderer-required](#renderer-required), [renderer-element](#renderer-element), [renderer-offline](#renderer-offline), [renderer-not-run](#renderer-not-run), [element-li](#element-li), [element-heading](#element-heading), [attr-id](#attr-id), [attr-lang](#attr-lang), [attr-alt](#attr-alt), [attr-role](#attr-role), [link-target](#link-target), [block-id-value](#block-id-value), [block-id-place](#block-id-place), [css-selectors](#css-selectors), [css-at-rules](#css-at-rules), [css-line-height](#css-line-height), [css-kerning](#css-kerning), [css-values](#css-values), [css-units](#css-units), [css-place](#css-place), [image-type](#image-type), [page-selectors](#page-selectors), [page-width](#page-width), [table-caption](#table-caption), [note-element](#note-element), [note-call](#note-call), [box-names](#box-names), [box-overlap](#box-overlap), [number-reference](#number-reference), [font-embedded](#font-embedded), [font-sealed](#font-sealed), [font-coverage](#font-coverage), [font-permission](#font-permission), [font-permission-unknown](#font-permission-unknown), [font-substitute](#font-substitute), [access-structure](#access-structure), [privacy-no-trace](#privacy-no-trace)

**Reader** (22): [claim-roles](#claim-roles), [list-unknown](#list-unknown), [file-parse](#file-parse), [file-name-read](#file-name-read), [edition-all](#edition-all), [renderer-skip](#renderer-skip), [renderer-damaged](#renderer-damaged), [element-display](#element-display), [link-open](#link-open), [block-id-twice](#block-id-twice), [css-cascade](#css-cascade), [hidden-text](#hidden-text), [hidden-kept](#hidden-kept), [space-collapse](#space-collapse), [space-br](#space-br), [image-bad](#image-bad), [note-reader](#note-reader), [number-stored](#number-stored), [access-order](#access-order), [access-pages-off](#access-pages-off), [secure-no-run](#secure-no-run), [secure-limits](#secure-limits)

**Paginator** (97): [claim-roles](#claim-roles), [claim-pages](#claim-pages), [list-unknown](#list-unknown), [file-parse](#file-parse), [file-name-read](#file-name-read), [edition-all](#edition-all), [renderer-skip](#renderer-skip), [renderer-damaged](#renderer-damaged), [element-display](#element-display), [css-cascade](#css-cascade), [css-no-defaults](#css-no-defaults), [css-first-sheet](#css-first-sheet), [css-line-height-missing](#css-line-height-missing), [css-font-size](#css-font-size), [css-logical](#css-logical), [hidden-text](#hidden-text), [space-collapse](#space-collapse), [space-br](#space-br), [space-empty](#space-empty), [break-uax14](#break-uax14), [break-dictionary](#break-dictionary), [break-soft-hyphen](#break-soft-hyphen), [break-image](#break-image), [break-long-word](#break-long-word), [line-fill](#line-fill), [line-justify](#line-justify), [line-shrink](#line-shrink), [line-stretch](#line-stretch), [bidi-uax9](#bidi-uax9), [bidi-note](#bidi-note), [bidi-align](#bidi-align), [script-common](#script-common), [script-separate](#script-separate), [mark-alone](#mark-alone), [line-box](#line-box), [line-raised](#line-raised), [letter-spacing](#letter-spacing), [space-no-kern](#space-no-kern), [block-margins](#block-margins), [block-padding-container](#block-padding-container), [block-border](#block-border), [border-width](#border-width), [list-marker](#list-marker), [list-number](#list-number), [image-size](#image-size), [image-line](#image-line), [image-wide](#image-wide), [image-tall](#image-tall), [image-bad](#image-bad), [page-size](#page-size), [page-margin](#page-margin), [page-cascade](#page-cascade), [page-width-broken](#page-width-broken), [page-side](#page-side), [page-background](#page-background), [page-fill](#page-fill), [page-relax](#page-relax), [page-short-block](#page-short-block), [page-forced](#page-forced), [page-forced-side](#page-forced-side), [page-margins](#page-margins), [page-tall-line](#page-tall-line), [table-grid](#table-grid), [table-auto](#table-auto), [table-fixed](#table-fixed), [table-place](#table-place), [table-rows](#table-rows), [table-borders](#table-borders), [table-borders-separate](#table-borders-separate), [table-pages](#table-pages), [table-row-tall](#table-row-tall), [table-head](#table-head), [table-head-alone](#table-head-alone), [table-caption-place](#table-caption-place), [note-place](#note-place), [note-area](#note-area), [note-fit](#note-fit), [note-split](#note-split), [note-carried](#note-carried), [note-too-many](#note-too-many), [box-place](#box-place), [number-page](#number-page), [number-target](#number-target), [number-stable](#number-stable), [font-formats](#font-formats), [font-sealed-say](#font-sealed-say), [font-choice](#font-choice), [font-overlap](#font-overlap), [font-replace](#font-replace), [font-precomposed](#font-precomposed), [font-synthesis](#font-synthesis), [font-size-adjust](#font-size-adjust), [access-order](#access-order), [access-paginator](#access-paginator), [secure-no-run](#secure-no-run), [secure-own-renderer](#secure-own-renderer), [secure-limits](#secure-limits)

**Editor** (20): [claim-roles](#claim-roles), [file-parse](#file-parse), [file-name-read](#file-name-read), [edition-all](#edition-all), [renderer-skip](#renderer-skip), [renderer-damaged](#renderer-damaged), [renderer-replace](#renderer-replace), [block-id-twice](#block-id-twice), [block-id-keep](#block-id-keep), [block-id-give](#block-id-give), [hidden-kept](#hidden-kept), [image-bad](#image-bad), [number-reference](#number-reference), [save-open](#save-open), [save-unknown](#save-unknown), [save-same](#save-same), [save-refuse](#save-refuse), [save-edition](#save-edition), [secure-no-run](#secure-no-run), [secure-limits](#secure-limits)

**Checker** (1): [check-report](#check-report)
<!-- /generated -->

## Appendix B. Names of the modules

These names are not part of the core. A checker that knows only the core reports them as not tested, and not as errors.

<!-- generated: module-names -->
**Layout** (`layout`)

- Properties: `columns`, `column-count`, `column-gap`, `column-rule-width`, `column-rule-style`, `column-rule-color`, `page`, `string-set`, `position`, `float`, `shape-outside`, `z-index`, `min-height`, `overflow`, `align-content`, `rotate`, `tab-size`, `white-space`, `caption-side`, `writing-mode`, `counter-reset`, `counter-increment`, `counter-set`, `footnote-display`, `--pagehtml-tab-stops`, `--pagehtml-column-widths`, `--pagehtml-gap-stretch-max`, `--pagehtml-place-x`, `--pagehtml-place-y`, `--pagehtml-flow`, `--pagehtml-wrap`, `--pagehtml-table-fit`, `--pagehtml-mirror-margins`, `--pagehtml-line-count`, `--pagehtml-line-height-min`, `--pagehtml-line-height-fit`, `--pagehtml-line-numbers`, `--pagehtml-facing-pages`, `--pagehtml-page-border`, `--pagehtml-page-border-top`, `--pagehtml-page-border-right`, `--pagehtml-page-border-bottom`, `--pagehtml-page-border-left`, `border-top-clip`, `border-clip`
- Values: `column` (`break-before`), `string()`, `element()` (`content`), a name, `:blank`, `:nth()`, `@footnote` (`@page`), `doc-endnotes` (`role`), `::marker` (selectors), `@supports not (position: running(x))` (at-rules)

**Typography** (`type`)

- Elements: `ruby`, `rt`
- Properties: `text-transform`, `font-variant-caps`, `font-variant-ligatures`, `font-variant-numeric`, `font-feature-settings`, `--pagehtml-letter-width`, `text-align-last`, `text-justify`, `text-autospace`, `hanging-punctuation`, `word-break`, `overflow-wrap`, `line-break`, `hyphens`, `hyphenate-limit-lines`, `hyphenate-limit-zone`, `line-height-step`, `line-snap`, `line-grid`, `text-emphasis-style`, `text-emphasis-position`, `text-decoration-style`, `text-decoration-color`, `text-decoration-thickness`, `text-decoration-skip-spaces`, `--pagehtml-line-breaking`, `--pagehtml-word-space-min`, `--pagehtml-word-space-max`, `--pagehtml-letter-space-max`, `--pagehtml-last-line-min`, `--pagehtml-hanging-part`, `--pagehtml-hyphenate-caps`, `--pagehtml-kashida`, `--pagehtml-hebrew-numbers`

**Styles** (`styles`)

- Attributes: `data-pagehtml-table-style`
- Properties: `--pagehtml-style-name`, `--pagehtml-style-parent`, `--pagehtml-style-for`, `--pagehtml-source-font`, `--pagehtml-theme-dark-1`, `--pagehtml-theme-light-1`, `--pagehtml-theme-dark-2`, `--pagehtml-theme-light-2`, `--pagehtml-theme-accent-1`, `--pagehtml-theme-accent-2`, `--pagehtml-theme-accent-3`, `--pagehtml-theme-accent-4`, `--pagehtml-theme-accent-5`, `--pagehtml-theme-accent-6`, `--pagehtml-theme-link`, `--pagehtml-theme-link-visited`, `--pagehtml-theme-heading-font`, `--pagehtml-theme-body-font`, `--pagehtml-theme-heading-font-complex`, `--pagehtml-theme-body-font-complex`
- Values: `:root` (selectors), `pagehtml-template` (`meta`)

**Fields** (`fields`)

- Elements: `time`
- Attributes: `aria-checked`, `aria-label`, `aria-readonly`, `aria-placeholder`, `data-pagehtml-checkbox-signs`, `data-pagehtml-field`, `data-pagehtml-field-type`, `data-pagehtml-field-options`, `data-pagehtml-field-empty`, `data-pagehtml-index`, `data-pagehtml-index-see`, `data-pagehtml-cite`, `data-pagehtml-cite-style`, `data-pagehtml-file`, `data-pagehtml-formula`, `data-pagehtml-formula-format`, `data-pagehtml-merge`, `data-pagehtml-today`
- Values: `counter()`, `target-text()` (`content`), `checkbox`, `textbox`, `combobox` (`role`)

**Review** (`review`)

- Elements: `ins`, `del`
- Attributes: `datetime`, `hidden`, `aria-details`, `data-pagehtml-review`, `data-pagehtml-author`, `data-pagehtml-time`, `data-pagehtml-comment-done`, `data-pagehtml-move`, `data-pagehtml-end`, `data-pagehtml-end-author`, `data-pagehtml-end-time`, `data-pagehtml-change`, `data-pagehtml-change-author`, `data-pagehtml-change-time`, `data-pagehtml-was`, `data-pagehtml-was-class`, `data-pagehtml-was-lang`, `data-pagehtml-was-dir`, `data-pagehtml-was-tag`
- Values: `comment` (`role`), `pagehtml-track` (`meta`)

**Graphics** (`graphics`)

- Elements: `math`, `mrow`, `mi`, `mn`, `mo`, `mtext`, `ms`, `mspace`, `mfrac`, `msqrt`, `mroot`, `msub`, `msup`, `msubsup`, `munder`, `mover`, `munderover`, `mmultiscripts`, `mprescripts`, `mtable`, `mtr`, `mtd`, `mstyle`, `mpadded`, `mphantom`, `menclose`, `merror`, `semantics`, `annotation`, `annotation-xml`
- Attributes: `display`, `displaystyle`, `alttext`, `xmlns`, `data-pagehtml-art`
- Properties: `object-view-box`, `aspect-ratio`, `scale`, `opacity`, `filter`, `text-shadow`, `-webkit-text-stroke`, `outline`, `outline-width`, `outline-style`, `outline-color`
- Values: `data:image/svg+xml` (`src`)

**Scholarly** (`scholarly`)

- Properties: `--pagehtml-index-order`, `--pagehtml-wide-letters`, `--pagehtml-opening-word`, `--pagehtml-opening-align`, `--pagehtml-note-area`, `--pagehtml-note-areas`
- Values: `pagehtml-daf`, `pagehtml-first-word(next-page)`, `@footnote name` (`@page`)

**Print** (`print`)

- Attributes: `data-pagehtml-fit`, `data-pagehtml-print`, `data-pagehtml-spread`
- Properties: `bleed`, `--pagehtml-ink-rrggbb`
<!-- /generated -->

## Appendix C. Standards this document relies on

Each link is to the version that was read. A later version of it does not change this document.

| Standard | What is taken from it |
|---|---|
| [HTML](https://html.spec.whatwg.org/multipage/), read on 24 December 2026 | Syntax, parsing, the first style sheet, the grid of a table |
| [CSS 2.1](https://www.w3.org/TR/2011/REC-CSS2-20110607/) | Boxes, margins, the height of lines, tables, the size of images |
| [CSS Syntax 3](https://www.w3.org/TR/2026/CRD-css-syntax-3-20261001/), [Selectors 4](https://www.w3.org/TR/2026/WD-selectors-4-20260122/), [CSS Cascade 5](https://www.w3.org/TR/2022/CR-css-cascade-5-20220113/) | Parsing, selectors, which declaration wins |
| [CSS Paged Media 3](https://www.w3.org/TR/2023/WD-css-page-3-20230914/) | `@page`, sides, margin boxes |
| [CSS Fragmentation 3](https://www.w3.org/TR/2018/CR-css-break-3-20181204/) | Where a page may end |
| [CSS Generated Content for Paged Media 3](https://www.w3.org/TR/2024/WD-css-gcpm-3-20240125/) | `target-counter()` |
| [CSS Text 3](https://www.w3.org/TR/2026/CRD-css-text-3-20260814/) | White space, soft hyphens, justification |
| [CSS Counter Styles 3](https://www.w3.org/TR/2021/CR-css-counter-styles-3-20210727/) | How numbers are written |
| [CSS Fonts 4](https://www.w3.org/TR/2026/WD-css-fonts-4-20261203/), [CSS Fonts 5](https://www.w3.org/TR/2026/WD-css-fonts-5-20261217/) | `@font-face`, `size-adjust` |
| [Unicode 17.0](https://www.unicode.org/versions/Unicode17.0.0/), with [UAX #9](https://www.unicode.org/reports/tr9/tr9-51.html), [UAX #14](https://www.unicode.org/reports/tr14/tr14-55.html) and [UAX #24](https://www.unicode.org/reports/tr24/tr24-39.html) | Characters, direction, line breaking, scripts |
| [WOFF 1](https://www.w3.org/TR/2012/REC-WOFF-20121213/), [WOFF 2](https://www.w3.org/TR/2024/REC-WOFF2-20240808/), [OpenType `OS/2`](https://learn.microsoft.com/en-us/typography/opentype/spec/os2#fstype) | Fonts, and the permission to embed them |
| [ARIA in HTML](https://www.w3.org/TR/2026/REC-html-aria-20260811/), [DPUB-ARIA 1.1](https://www.w3.org/TR/2025/REC-dpub-aria-1.1-20250612/) | The roles of notes |
