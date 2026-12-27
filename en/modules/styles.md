# PageHTML 1: Styles

**Module `styles` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

A document has a "Heading" and a "Quotation", a set of colors, and tables that look alike. This module gives them names, so that a person can change all of them in one place, and so that they go on being styles in a word processor. It changes nothing in how CSS works: a named style is a class, a theme is a set of custom properties, and a table style is a class and rules for cells.

The module adds to [the core](../core.md), whose words, roles and rules hold here too.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Styles with names](#2-styles-with-names)
- [3. Themes](#3-themes)
- [4. Styles of tables](#4-styles-of-tables)
- [5. The template](#5-the-template)
- [6. Saving a file again](#6-saving-a-file-again)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Names

<!-- generated: own -->
| Property | Values | Initial | Inherited | On |
|---|---|---|---|---|
| `--pagehtml-style-name` | `<string>` | `none` | no | a rule |
| `--pagehtml-style-parent` | `<string>` | `none` | no | a rule |
| `--pagehtml-style-for` | `table` | `none` | no | a rule |
| `--pagehtml-source-font` | `<string>` | `none` | no | a rule or an element |
<!-- /generated -->

A theme has these names, in a rule whose selector is `:root`. [Section 3](#3-themes) says what each may be.

| What | Names |
|---|---|
| Colors of text and background | `--pagehtml-theme-dark-1`, `--pagehtml-theme-light-1`, `--pagehtml-theme-dark-2`, `--pagehtml-theme-light-2` |
| Colors that stand out | `--pagehtml-theme-accent-1` to `--pagehtml-theme-accent-6` |
| Colors of links | `--pagehtml-theme-link`, `--pagehtml-theme-link-visited` |
| Fonts | `--pagehtml-theme-heading-font`, `--pagehtml-theme-body-font`, and for Hebrew and Arabic letters `--pagehtml-theme-heading-font-complex`, `--pagehtml-theme-body-font-complex` |

<!-- generated: attributes -->
| Attribute | On | Values |
|---|---|---|
| `data-pagehtml-table-style` | `table` |  |
<!-- /generated -->

The `meta` named `pagehtml-template` is described in [section 5](#5-the-template).

### 1.2 Without the module

A program that does not know this module shows the same text. It shows the same pages too, but for the colors and fonts that come from a theme: those are read by whoever reads `var()`, as every browser does. All the other names of the module are for editing, and nothing on the page depends on them.

## 2. Styles with names

A named style is a class, or the name of an element, such as `h1`, with a rule that says its name:

```html valid
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="pagehtml" content="1">
<title>Two styles</title>
<style>
html { font-size: 11pt; line-height: 1.4; font-kerning: normal; }
.text { --pagehtml-style-name: "Body Text"; margin: 0 0 6pt; }
.quote { --pagehtml-style-name: "Quotation"; --pagehtml-style-parent: "Body Text"; margin: 0 24pt 6pt; font-style: italic; }
</style>
</head>
<body>
<p class="text">He said:</p>
<p class="quote">The map is not the land.</p>
</body>
</html>
```

<a id="style-name"></a>**style-name** · *writer* · `--pagehtml-style-name` is the name of a style as a person sees it. It MUST be a string, and stands in the rule of the style, whose selector is one class or one element. Two styles SHOULD NOT have one name.

<a id="style-parent"></a>**style-parent** · *writer* · `--pagehtml-style-parent` is the name of the style that this one was made from. It MUST be a string, and SHOULD be the `--pagehtml-style-name` of a style in the file.

<a id="style-whole"></a>**style-whole** · *reader, paginator* · Nothing passes from a style to the styles made from it. A program MUST take the look of the text from the rules of CSS alone, as if `--pagehtml-style-name`, `--pagehtml-style-parent` and `--pagehtml-style-for` were not written. So the rule of a style has all that the style says, also what its parent says.

<a id="style-edit"></a>**style-edit** · *editor* · An editor that changes a style whose name others have as their parent SHOULD carry the change over to them, but for what they say otherwise, since nothing passes by itself. An editor that changes the name of a style MUST change it in every `--pagehtml-style-parent` that names it.

<a id="style-known"></a>**style-known** · *writer* · Some names say what the paragraphs are for, so that a program can build them anew: `TOC 1` to `TOC 9` for a table of contents by its levels, `Table of Figures` for a list of figures or tables, `Index 1` to `Index 9` for an index, and `Index Heading` for a letter above a group in it. A writer SHOULD use these names for such lists, and SHOULD NOT use them for anything else. They are in English whatever the language of the document is.

<a id="style-known-keep"></a>**style-known-keep** · *reader, paginator* · Such a list is ordinary text of the file. A program MUST show it as it is written, and MUST NOT add lines to it or take lines away.

## 3. Themes

A theme is a set of colors and fonts that a document names once and uses in many places.

```html valid
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="pagehtml" content="1">
<title>A theme</title>
<style>
:root {
  --pagehtml-theme-accent-1: #1f4e79;
  --pagehtml-theme-accent-1-lighter-80: hsl(from var(--pagehtml-theme-accent-1) h s calc(l * 0.2 + 80));
  --pagehtml-theme-heading-font: "Lato", "Arial";
}
html { font-size: 11pt; line-height: 1.4; font-kerning: normal; }
h1 { font-family: var(--pagehtml-theme-heading-font); color: var(--pagehtml-theme-accent-1); }
.note { background-color: var(--pagehtml-theme-accent-1-lighter-80); }
</style>
</head>
<body>
<h1>Maps</h1>
<p class="note">All of them are old.</p>
</body>
</html>
```

<a id="theme-root"></a>**theme-root** · *writer* · A rule whose selector is `:root` alone MAY define names of a theme, and values that another module puts there. It MUST NOT have any property but custom ones. `:root` MUST NOT be part of another selector.

<a id="theme-value"></a>**theme-value** · *writer* · The value of a color MUST be `#rgb`, `#rrggbb`, or a shade as in **theme-shade**. The value of a font MUST be a list of families in quotes, with commas between them.

<a id="theme-shade"></a>**theme-shade** · *writer* · A shade is another color of the theme, lighter or darker. Its name is the name of that color with `-lighter-` or `-darker-` and a number of percent after it. Its value MUST be `hsl(from var(<color>) h s calc(l * <number>))`, or the same with ` + <number>` after the first number, where `<color>` is a name that `:root` defines and that does not lead back to the shade itself. *N* percent lighter is `l * (1 − N/100) + N`, and *N* percent darker is `l * (1 − N/100)`. No other `hsl(from …)`, and no other `calc()` in a color, is in the format.

<a id="theme-use"></a>**theme-use** · *writer* · `var(<name>)` MAY stand wherever a color may, for a name of a color, and in `font-family`, for a name of fonts. The name MUST be one that `:root` defines. A `var()` SHOULD NOT have a second value.

<a id="theme-compute"></a>**theme-compute** · *paginator* · A paginator MUST put in place of `var()` the value that `:root` defines, wherever in the sheets it stands, the last one when there are several. A shade MUST be computed in HSL as in [CSS Color 5](https://www.w3.org/TR/css-color-5/#relative-HSL): the hue and the saturation of the color, and the new lightness, from 0 to 100, which is cut to that range.

<a id="theme-missing"></a>**theme-missing** · *paginator* · When a name that is used is not defined, or is not of the kind that is asked for, the declaration MUST count as if it were not written, and the paginator MUST report it.

<a id="theme-source"></a>**theme-source** · *writer* · A name of fonts with `-source` after it, such as `--pagehtml-theme-body-font-source`, MAY say how the first font was called in the file that the document came from. It is for a program that writes such a file again, and MUST NOT be used in a `var()`.

### 3.1 A font that was replaced

<a id="font-source"></a>**font-source** · *writer* · Where another font was put in place of the one that a document asked for, as in [font-substitute](../core.md#font-substitute), `--pagehtml-source-font` MAY say the name of the first. It MUST be a string.

<a id="font-source-ignored"></a>**font-source-ignored** · *paginator* · `--pagehtml-source-font` MUST NOT have a part in choosing a font or in measuring text.

## 4. Styles of tables

A table style is a class on `table`, and rules for the cells by their place. Other classes, beside it, say which parts of the style the table shows.

<a id="table-style"></a>**table-style** · *writer* · The rule of the class MUST have `--pagehtml-style-for: table`, and SHOULD have a `--pagehtml-style-name`. The look of each part SHOULD be written with these selectors, where `.c` stands for the class, so that an editor knows which part a rule is of:

| Part | Selector | The table shows it when it has |
|---|---|---|
| Every cell | `.c > * > tr > *` | the class of the style |
| Columns in bands | `.c.col-bands > tbody > tr > :nth-child(odd)` | the class `col-bands` |
| Rows in bands | `.c.bands > tbody > tr:nth-child(odd) > *` | the class `bands` |
| First column | `.c.first-col > tbody > tr > :first-child` | the class `first-col` |
| Last column | `.c.last-col > tbody > tr > :last-child` | the class `last-col` |
| Last row | `.c.last-row > tbody > tr:last-child > *` | the class `last-row` |
| Head | `.c > thead > tr > *` | a `thead` |

What is said of the letters is said of the paragraphs in the cells too, with `X, X > p` for a selector `X`.

<a id="table-style-order"></a>**table-style-order** · *writer* · Where two parts reach one cell, the rules of CSS decide between them. A writer SHOULD write the parts in the order of the table above, from the first to the last.

<a id="table-style-name"></a>**table-style-name** · *writer* · In a file that has the look written on the cells themselves, `data-pagehtml-table-style` on the `table` MAY say which table style it came from. Its value is the class of the style, and after it, with spaces between them, the parts that the table shows: `head` and the classes of the table above.

<a id="table-style-ignored"></a>**table-style-ignored** · *reader, paginator* · `data-pagehtml-table-style` MUST NOT change what the table looks like.

## 5. The template

<a id="template-name"></a>**template-name** · *writer* · A `<meta name="pagehtml-template" content="…">` in the `head` MAY name the kind of document, such as `book`. The name MUST start with a lowercase Latin letter, have only lowercase Latin letters, digits and hyphens, and be at most 64 characters long.

<a id="template-ignored"></a>**template-ignored** · *reader, paginator* · The name of the template MUST NOT change anything on the page. An editor may choose by it which tools to show. One that does not know the name opens the file like any other. What the file wants to look like is written in it, property after property, and never by the name of a template.

## 6. Saving a file again

<a id="style-keep"></a>**style-keep** · *editor* · An editor MUST keep the names of the styles, the names of the theme and where they are used, `--pagehtml-source-font`, `data-pagehtml-table-style` and the template, also where the pages would be the same without them. In particular, it MUST NOT write the value of a color or of a font in place of the `var()` that names it.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (13): [style-name](#style-name), [style-parent](#style-parent), [style-known](#style-known), [theme-root](#theme-root), [theme-value](#theme-value), [theme-shade](#theme-shade), [theme-use](#theme-use), [theme-source](#theme-source), [font-source](#font-source), [table-style](#table-style), [table-style-order](#table-style-order), [table-style-name](#table-style-name), [template-name](#template-name)

**Reader** (4): [style-whole](#style-whole), [style-known-keep](#style-known-keep), [table-style-ignored](#table-style-ignored), [template-ignored](#template-ignored)

**Paginator** (7): [style-whole](#style-whole), [style-known-keep](#style-known-keep), [theme-compute](#theme-compute), [theme-missing](#theme-missing), [font-source-ignored](#font-source-ignored), [table-style-ignored](#table-style-ignored), [template-ignored](#template-ignored)

**Editor** (2): [style-edit](#style-edit), [style-keep](#style-keep)
<!-- /generated -->
