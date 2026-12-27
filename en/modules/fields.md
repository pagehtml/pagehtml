# PageHTML 1: Fields

**Module `fields` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module is for text that comes from somewhere: a number that counts figures, the text of a heading that is named elsewhere, today's date, a box to check, a place to fill in, an index, a citation, a sum in a table, a name out of a list. The file always holds the last text beside the source of it. A program that computes nothing shows the document whole.

The module adds to [the core](../core.md), whose words, roles and rules hold here too. References to a page number are of the core.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. What the paginator writes](#2-what-the-paginator-writes)
- [3. Dates](#3-dates)
- [4. Places to fill in](#4-places-to-fill-in)
- [5. An index](#5-an-index)
- [6. Citations](#6-citations)
- [7. Names, sums and lists](#7-names-sums-and-lists)
- [8. Bringing up to date](#8-bringing-up-to-date)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Elements

<!-- generated: elements -->
`time`
<!-- /generated -->

### 1.2 Attributes

<!-- generated: attributes -->
| Attribute | On | Values |
|---|---|---|
| `aria-checked` | `span` |  |
| `aria-label` | `span` |  |
| `aria-readonly` | `span` |  |
| `aria-placeholder` | `span` |  |
| `data-pagehtml-checkbox-signs` | `span` |  |
| `data-pagehtml-field` | `span` |  |
| `data-pagehtml-field-type` | `span` | `date` |
| `data-pagehtml-field-options` | `span` | `<string-list>` |
| `data-pagehtml-field-empty` | `span` | `true \| false` |
| `data-pagehtml-index` | `span` |  |
| `data-pagehtml-index-see` | `span` |  |
| `data-pagehtml-cite` | `span` |  |
| `data-pagehtml-cite-style` | `span` |  |
| `data-pagehtml-file` | `span` |  |
| `data-pagehtml-formula` | `span` |  |
| `data-pagehtml-formula-format` | `span` |  |
| `data-pagehtml-merge` | `span` |  |
| `data-pagehtml-today` | `time` | `long \| weekday \| short \| hebrew \| hebrew-weekday` |
<!-- /generated -->

It also adds the roles `checkbox`, `textbox` and `combobox` on a `span`, and the functions `counter()` and `target-text()` in the `content` of elements.

### 1.3 Kinds of values

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<string-list>` | `a JSON array of strings` |
<!-- /generated -->

### 1.4 Without the module

A program without this module shows the text that is in the file. Nothing in it can be filled in or brought up to date.

## 2. What the paginator writes

<a id="number-count"></a>**number-count** · *paginator* · A `span` with `counter-increment: name; content: counter(name)` MUST add one to the counter of that name, by the order in the file, and show it, in the counter style that is written, if one is. With `counter-set: name 7` in place of the first the number is 7, and the next go on from it. With neither, the last number is shown again. Each name is a series of its own, such as figures or tables.

```html valid-body
<p>Figure <span style="counter-increment: figure; content: counter(figure)">1</span>. The old harbor.</p>
```

<a id="number-here"></a>**number-here** · *paginator* · A `span` with `content: counter(page)` MUST show the number of the page its line is on, and with `counter(pages)` how many pages there are.

<a id="text-reference"></a>**text-reference** · *paginator* · An `a` with `content: target-text(attr(href url))` MUST show the text of the paragraph its target is in, all of it, on one line, with no images and no signs of notes, and in the look of the reference itself.

<a id="text-reference-loop"></a>**text-reference-loop** · *writer, paginator* · A reference MUST NOT be to a text that holds the reference itself, also by way of another. When it is, its text MUST stay as it is written in the file, and it MUST be reported.

## 3. Dates

<a id="date-write"></a>**date-write** · *writer* · A date is a `time` whose `datetime` MUST be a day there is, as `YYYY-MM-DD`. Its text is written in any way. With `data-pagehtml-today` it is the day the file was opened on. The value is the form of the text, and MUST be one of these. The first three are the forms `long`, `full` and `short` of the Unicode CLDR in the language of the text:

| Value | For example |
|---|---|
| `long` | December 23, 2026 |
| `weekday` | Wednesday, December 23, 2026 |
| `short` | 12/23/26 |
| `hebrew` | the day in the Hebrew calendar, in Hebrew: י״ג בטבת תשפ״ז |
| `hebrew-weekday` | the same, after the day of the week |

<a id="date-open"></a>**date-open** · *editor* · An editor that opens a file with `data-pagehtml-today` MUST write the day it is opened on, both in `datetime` and in the text. When the text is not the day of `datetime` in that form, someone wrote it by hand, and it MUST stay.

<a id="date-show"></a>**date-show** · *reader, paginator* · A program that only shows the file MUST show the date that is written.

## 4. Places to fill in

<a id="checkbox-write"></a>**checkbox-write** · *writer* · A box to check is a `span` with `role="checkbox"`. Its `aria-checked` MUST be `true` or `false`, and its text MUST be one character, the sign of that state. The signs are ☒ and ☐. Where they are others, `data-pagehtml-checkbox-signs` MUST be exactly the two, the checked one first.

<a id="checkbox-state"></a>**checkbox-state** · *reader, editor* · When `aria-checked` and the sign do not agree, the attribute decides. An editor that changes the state MUST change both.

<a id="field-write"></a>**field-write** · *writer* · A place to fill in is a `span` with `role="textbox"`, or `role="combobox"` for a list, and `data-pagehtml-field`, its name. Neither the role nor the name MUST stand without the other. A name MUST be of one field alone. Several elements of one name are one field when they follow each other in one paragraph with nothing between them, or only a `br`, which is then of the field. `aria-label` is what is asked, and `aria-placeholder` is a hint. With `data-pagehtml-field-type="date"` a date is asked for.

```html valid-body
<p>Name: <span role="textbox" data-pagehtml-field="name" aria-label="Name" aria-placeholder="full name"
  data-pagehtml-field-empty="true">full name</span></p>
```

<a id="field-list"></a>**field-list** · *writer* · A field with `role="combobox"` MUST have `data-pagehtml-field-options`, an array of strings in JSON, such as `["Haifa","Jaffa"]`. Each string is one choice, in this order, with its spaces, also when it is empty or there twice. With `aria-readonly="true"` only one of them can be chosen, and without it another text can be written.

<a id="field-show"></a>**field-show** · *reader, paginator* · What is in a field is text of its paragraph, and MUST be shown and printed as any text is. With `data-pagehtml-field-empty="true"` the field waits to be filled in, and its text is the hint, which is shown and printed too.

<a id="field-fill"></a>**field-fill** · *editor* · An editor that fills in a field MUST put the text in place of the hint, take off `data-pagehtml-field-empty`, and keep the name, the label, the hint and the choices.

<a id="field-broken"></a>**field-broken** · *reader, editor* · When the choices are not an array of strings, the program MUST report it, show the text of the field, and keep the attribute as it is.

## 5. An index

<a id="index-write"></a>**index-write** · *writer* · A place in the index is a `span` with `data-pagehtml-index`: the entry, and under it others, with colons between them, as in `places:Haifa`. It MUST NOT be empty, and there MUST be no more than nine levels. A colon in a name is `\:`. With `data-pagehtml-index-see` the entry points to another name and not to a page, and it MUST NOT stand without `data-pagehtml-index`. A text with several entries is one `span` in another.

<a id="index-anchor"></a>**index-anchor** · *writer* · Before a place in the index there SHOULD be an `a` with an `id`, to which the page numbers of the index point.

<a id="index-made"></a>**index-made** · *writer, editor* · The index itself is paragraphs whose styles are named `Index 1` to `Index 9`, with `Index Heading` for a letter above a group. Its page numbers SHOULD be references to a page. An editor that brings it up to date makes these paragraphs again from the places, sorted by the language, with no page twice in an entry.

## 6. Citations

<a id="cite-write"></a>**cite-write** · *writer* · `data-pagehtml-cite` on a `span` MUST be an array in CSL-JSON, with an `id` and the source itself in `itemData` for each source, and where needed `locator`, `prefix`, `suffix` and `suppress-author`. The source is written in each citation of it, so that a citation that is copied to another file takes it along. `data-pagehtml-cite-style` MUST be `apa`, `mla`, `chicago` or `ieee`, and the same in all the file.

```html valid-body
<p>So it is written <span data-pagehtml-cite-style="apa"
  data-pagehtml-cite='[{"id":"cohen","itemData":{"type":"book","title":"Maps","author":[{"family":"Cohen"}]}}]'>(Cohen)</span>.</p>
```

<a id="cite-list"></a>**cite-list** · *writer, editor* · The list of sources is paragraphs of a style that is named `Bibliography`. When two citations have one `id` and other sources in them, an editor MUST keep both, and report it before it makes the list.

## 7. Names, sums and lists

<a id="file-write"></a>**file-write** · *writer* · `data-pagehtml-file` on a `span` says that its text is the name of the file. It MUST be `name`, without the ending, or `full`, with it. In a file named `book.page.html` they are `book.page` and `book.page.html`. There is no path in it.

<a id="file-open"></a>**file-open** · *editor* · An editor SHOULD write the name when it opens the file and when it saves it. When it does not know the name, the text MUST stay.

<a id="formula-write"></a>**formula-write** · *writer* · `data-pagehtml-formula` on a `span` in a cell of a table is a formula, such as `SUM(ABOVE)`, `B2*C2` or `AVERAGE(B2:B9)`. It MUST NOT be empty. `A1` is the first cell in the direction of the table. The functions are `SUM`, `AVERAGE`, `COUNT`, `MIN`, `MAX`, `PRODUCT`, `ABS`, `INT`, `ROUND` and `MOD`, and the directions are `ABOVE`, `BELOW`, `LEFT` and `RIGHT`. `data-pagehtml-formula-format` is the form of the number, such as `#,##0.00`, and MUST NOT stand without a formula.

<a id="merge-write"></a>**merge-write** · *writer* · `data-pagehtml-merge` on a `span` is the name of a column in a list. It MUST NOT be empty. For each row of the list a program makes a plain document, with the value of the row in place of the text.

## 8. Bringing up to date

<a id="update-show"></a>**update-show** · *reader, paginator* · A program that shows the file MUST show the last text of each field of sections 3 to 7. It MUST NOT compute it again from the clock of the computer, from a temporary name of the file, or from another source.

<a id="update-keep"></a>**update-keep** · *editor* · An editor that does not compute a field MUST keep its text, its source and its look. Beside a new result it MUST keep the source.

<a id="update-order"></a>**update-order** · *editor* · Fields MUST be computed in the order in which they depend on each other. When one cannot be, because of a loop, a division by zero, a source that is not there or a formula the program does not know, the last text of it and of all that depend on it MUST stay, and the reason MUST be reported. An empty text or a zero MUST NOT stand for a result that failed.

<a id="update-same"></a>**update-same** · *editor* · This edition does not promise that two programs give the same text for a citation or a formula. A program that computes them SHOULD say which language and which rules it goes by.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (13): [text-reference-loop](#text-reference-loop), [date-write](#date-write), [checkbox-write](#checkbox-write), [field-write](#field-write), [field-list](#field-list), [index-write](#index-write), [index-anchor](#index-anchor), [index-made](#index-made), [cite-write](#cite-write), [cite-list](#cite-list), [file-write](#file-write), [formula-write](#formula-write), [merge-write](#merge-write)

**Reader** (5): [date-show](#date-show), [checkbox-state](#checkbox-state), [field-show](#field-show), [field-broken](#field-broken), [update-show](#update-show)

**Paginator** (7): [number-count](#number-count), [number-here](#number-here), [text-reference](#text-reference), [text-reference-loop](#text-reference-loop), [date-show](#date-show), [field-show](#field-show), [update-show](#update-show)

**Editor** (10): [date-open](#date-open), [checkbox-state](#checkbox-state), [field-fill](#field-fill), [field-broken](#field-broken), [index-made](#index-made), [cite-list](#cite-list), [file-open](#file-open), [update-keep](#update-keep), [update-order](#update-order), [update-same](#update-same)
<!-- /generated -->
