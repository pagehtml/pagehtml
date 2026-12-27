# PageHTML 1: Layout

**Module `layout` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module has what a book, a report or a newspaper needs beyond one column of text: sections with pages of their own, running heads that follow the text, columns, tabs, numbers in several levels, text around an image, boxes at a place on the page, and more ways to set tables and notes. Most of it is CSS that browsers do not all draw, with one meaning chosen where CSS leaves a choice.

The module adds to [the core](../core.md), whose words, roles and rules hold here too. A length, a percentage or a color is as the core says.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Pages](#2-pages)
- [3. Running heads](#3-running-heads)
- [4. Columns](#4-columns)
- [5. Tabs](#5-tabs)
- [6. Numbers in several levels](#6-numbers-in-several-levels)
- [7. Text around an image](#7-text-around-an-image)
- [8. Boxes at a place on the page](#8-boxes-at-a-place-on-the-page)
- [9. More on tables](#9-more-on-tables)
- [10. More on notes](#10-more-on-notes)
- [11. The height of a line on the page](#11-the-height-of-a-line-on-the-page)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Properties of CSS

<!-- generated: css -->
| Property | Where, and its values |
|---|---|
| `columns` | elements: `auto \| <integer [1,∞]>`<br>`@footnote`: `<integer [1,∞]>` |
| `column-count` | elements, `@footnote`: `auto \| <integer [1,∞]>` |
| `column-gap` | elements, `@footnote`: `normal \| <length [0,∞]>` |
| `column-rule-width` | elements: `thin \| medium \| thick \| <length [0,∞]>` |
| `column-rule-style` | elements: `<line-style>` |
| `column-rule-color` | elements: `<color>` |
| `page` | elements: `<name>` |
| `string-set` | elements: `<named-strings>` |
| `position` | elements: `static \| absolute \| <running>` |
| `float` | elements: `none \| footnote \| left \| right` |
| `shape-outside` | elements: `none \| <polygon> \| <inset>` |
| `z-index` | elements: `auto \| <integer>` |
| `min-height` | elements: `auto \| <length [0,∞]>` |
| `overflow` | elements: `visible \| hidden` |
| `align-content` | elements, `@page`: `normal \| start \| center \| end \| space-between` |
| `rotate` | elements: `none \| <angle>` |
| `tab-size` | elements: `<length [0,∞]>` |
| `white-space` | elements: `normal \| pre` |
| `caption-side` | elements: `top \| bottom` |
| `writing-mode` | elements, `@page`: `horizontal-tb \| vertical-rl \| sideways-rl \| sideways-lr` |
| `counter-reset` | elements: `<counters>`<br>`@page`: `footnote \| none` |
| `counter-increment` | elements: `<counters>` |
| `counter-set` | elements: `<counters-set>` |
| `footnote-display` | elements: `block \| inline \| compact` |
| `border-top-clip` | `@footnote`: `<clip>` |
| `border-clip` | `@footnote`: `<clip>` |
<!-- /generated -->

It also adds the value `column` to `break-before`, the role `doc-endnotes` on a `section`, the shorthand `column-rule`, the rule `::marker`, and `string()` and `element()` in the `content` of a margin box.

### 1.2 Properties of this format

<!-- generated: own -->
| Property | Values | Initial | Inherited | On |
|---|---|---|---|---|
| `--pagehtml-tab-stops` | `none \| <tab-stops>` | `none` | yes | paragraphs |
| `--pagehtml-column-widths` | `none \| <column-widths>` | `none` | no | an element with columns |
| `--pagehtml-gap-stretch-max` | `none \| <length [0,∞]>` | `0.5em` | no | an element with columns and align-content: space-between |
| `--pagehtml-place-x` | `<place-x>` | `column 0` | no | position: absolute |
| `--pagehtml-place-y` | `<place-y>` | `paragraph 0` | no | position: absolute |
| `--pagehtml-flow` | `none \| <name>` | `none` | no | a div with position: absolute and a height |
| `--pagehtml-wrap` | `none \| both` | `none` | no | what floats |
| `--pagehtml-table-fit` | `none \| <table-fit>` | `none` | no | table |
| `--pagehtml-mirror-margins` | `none \| auto` | `none` | yes | blocks |
| `--pagehtml-line-count` | `auto \| none` | `auto` | yes | blocks |
| `--pagehtml-line-height-min` | `none \| <length [0,∞]>` | `none` | yes | paragraphs |
| `--pagehtml-line-height-fit` | `none \| <positive-number> \| <positive-length>` | `none` | yes | paragraphs |
| `--pagehtml-line-numbers` | `none \| <line-numbers>` | `none` | no | @page |
| `--pagehtml-facing-pages` | `none \| balance` | `none` | no | @page |
| `--pagehtml-page-border` | `none \| <page-side>` | `none` | no | @page |
| `--pagehtml-page-border-top` | `none \| <page-side>` | `none` | no | @page |
| `--pagehtml-page-border-right` | `none \| <page-side>` | `none` | no | @page |
| `--pagehtml-page-border-bottom` | `none \| <page-side>` | `none` | no | @page |
| `--pagehtml-page-border-left` | `none \| <page-side>` | `none` | no | @page |
<!-- /generated -->

### 1.3 Kinds of values

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<length>` | `a number and a unit (px pt pc mm cm in q em rem), or 0` |
| `<integer>` | `a whole number` |
| `<color>` | `a name, #hex, rgb(), hsl(), or a name of the theme` |
| `<name>` | `letters, digits, - and _, starting with none of the digits and -` |
| `<positive-length>` | `a length above 0` |
| `<positive-number>` | `a number above 0` |
| `<line-style>` | `the styles of the lines of a border` |
| `<named-strings>` | `a name and what it holds, with a comma between two` |
| `<running>` | `running(<name>)` |
| `<polygon>` | `polygon(<corners>) content-box` |
| `<inset>` | `inset(<top> <right> 0 <left>)` |
| `<angle>` | `a number and deg, grad, rad or turn` |
| `<counters>` | `[ <name> <integer>? ]+ \| none` |
| `<counters-set>` | `as <counters>; the counter page is 1 or more` |
| `<tab-stops>` | `[ <length> [ start \| center \| end \| decimal ]? [ dotted \| dashed \| solid ]? ]#` |
| `<column-widths>` | `the width of a column and the gap after it, in turns` |
| `<place-x>` | `[ column \| margin \| page ] [ <length> \| left \| center \| right ]` |
| `<place-y>` | `[ paragraph \| margin \| page ] [ <length> \| top \| center \| bottom ]` |
| `<table-fit>` | `shrink <number (0,1]>?` |
| `<line-numbers>` | `<integer> [ from <integer> ]? [ page \| section \| document ]? <length>?` |
| `<page-side>` | `<length> <line-width> [ <line-style> \| <name of a pattern> ] <color>` |
| `<clip>` | `the part of the line above the notes that is drawn` |
<!-- /generated -->

### 1.4 Without the module

A program without this module treats the names above as unknown: it shows the whole text, in the order of the file. A box, a floating image and a running head stand where they are written. Numbers of several levels are not shown. Pages come out otherwise than here.

<a id="layout-report"></a>**layout-report** · *paginator* · Where this text says that a thing is not in the format in some place, such as columns in a cell, a paginator that meets it there MUST lay out the element as if the property were not written, and MUST report it.

## 2. Pages

### 2.1 Pages with a name

<a id="page-name"></a>**page-name** · *writer* · `page: <name>` on a block MAY put it on pages with that name, and `@page <name>` describes them. Such a rule MAY have a `size`. After the name it MAY have the selectors of the core, `:blank` or `:nth(1 of <name>)`, and then no `size`. In `:nth()` the name MUST be that of the rule, and the number MUST be 1.

<a id="page-name-block"></a>**page-name-block** · *paginator* · The name of a block MUST be the `page` of the nearest element around it, or of itself, that writes one. The name of a page is that of the block it starts with, and that of an empty page is the one of the page after it. Between two blocks with different names, or one with a name and one with none, there MUST be a forced page break.

<a id="page-name-cascade"></a>**page-name-cascade** · *paginator* · A rule with a name MUST hold only for pages of that name. A declaration under a name wins over one under `:first`, `:blank` or a side with no name. Under one name, `:nth()`, `:first` and `:blank` are equal. They win over a side, and a side over the name alone. What the rules of a name do not say is as in the rules with no name.

<a id="page-name-first"></a>**page-name-first** · *paginator* · `@page <name>:nth(1 of <name>)` MUST hold for each page that starts with the first block of a run of blocks with that name. An empty page before it is not that page.

<a id="page-name-width"></a>**page-name-width** · *paginator* · Text MUST be broken by the width of the pages of its name. [page-width](../core.md#page-width) holds for the pages of each name by themselves, so pages of different names MAY differ in width, also by the size of the sheet.

### 2.2 Empty pages

<a id="page-blank"></a>**page-blank** · *paginator* · `@page :blank` MUST hold only for a page that was added so that a block may start on the side it asks for. With no such rule, the page has what every page has. A box that the rule does not name stays as in the other rules, so a file that wants a page with nothing on it writes `content: none` for each box.

### 2.3 The number of a page

<a id="page-number-set"></a>**page-number-set** · *paginator* · `counter-set: page <n>` on a block MUST give the number *n* to the page on which the first line of the block stands, and the pages after it go on from there. Of several on one page the last counts. The side of a page is by its place in the document, and not by its number. `counter(pages)` stays the number of pages in the document.

### 2.4 The place of the text on a page

<a id="page-align"></a>**page-align** · *paginator* · `align-content` in `@page` says where the text stands in the height of the page, above the footnotes. `center` and `end` MUST move all of it down, to the middle or to the bottom. `space-between` MUST share the free height equally between the blocks of the page, where a table is one block. It MUST NOT do so on the last page, on a page before a forced break or before pages of another name, nor with columns.

<a id="page-mirror"></a>**page-mirror** · *paginator* · With `--pagehtml-mirror-margins: auto`, the `margin-left` and `margin-right` of a block and of the elements around it are as written on pages of the side of the first page, and MUST change places on the other side. The width of the lines stays, and so do the lines. In a cell and in columns it has no effect.

<a id="page-facing"></a>**page-facing** · *paginator* · With `--pagehtml-facing-pages: balance`, two pages that lie open together SHOULD end at the same height, by the steps of [section 2.7](#27-facing-pages). Where no step succeeds, the pages MUST stay as they were.

### 2.5 Borders of a page

<a id="page-border"></a>**page-border** · *paginator* · `--pagehtml-page-border` draws a line on all four sides of the sheet, and `-top`, `-right`, `-bottom` and `-left` on one. The first length is the distance from the edge of the sheet to the outer side of the line, and the second is its width. The lines MUST NOT take place or move any text. They are drawn above the background of the page and under the text. A side with the style `none` is not drawn, and its distance says where the sides next to it end.

<a id="page-border-pattern"></a>**page-border-pattern** · *paginator* · In place of a style, the value MAY be the name of a pattern: `squares`, `checks`, `diamonds`, `dots`, `stars`, `hearts`, `flowers`, `triangles`, `zigzag` or `waves`. The width is then the side of one drawing. There MUST be one drawing in each corner and a whole number of them between, stretched a little to fill the side, with their tops to the outside. `thick-thin` and `thin-thick` are two lines, 60% and 20% of the width with 20% between, named from the outside in. The drawings themselves are the choice of the paginator.

### 2.6 Numbers of lines

<a id="line-numbers"></a>**line-numbers** · *paginator* · `--pagehtml-line-numbers: <n>` MUST write, beside each line whose number is a multiple of *n*, that number, on the baseline of the line, on the side where the lines of the document start. `from <m>` makes the first line *m* in place of 1. The count starts anew on every page (`page`, which holds when nothing is written), at every run of pages of one name (`section`), or never (`document`). The length at the end is the distance from the text to the number: 18pt when it is not written, and 9pt in columns, where each column has its numbers beside it.

<a id="line-numbers-skip"></a>**line-numbers-skip** · *paginator* · Lines of tables, of notes, of boxes, and of blocks with `--pagehtml-line-count: none` MUST NOT be counted. The numbers are in the font and size of `body`, and are no part of the text.

### 2.7 Facing pages

Two pages face each other when they lie open together by their sides. The bottom of a page with footnotes is the bottom of its text area, since the notes stand there. That of another page is the bottom of its last line. Less than half a line of difference counts as none. The steps are, in this order, up to the first that succeeds:

1. The longer page ends higher, at the height of the shorter.
2. Both end one line higher still.
3. One paragraph that is justified, has five lines or more and stands whole on the two pages is broken into one line more or one line less, by itself or together with step 1.

<a id="page-facing-limits"></a>**page-facing-limits** · *paginator* · A page MUST NOT be made shorter by more than two lines, and a page with footnotes not at all. No rule of a page end that was kept may be broken. The changed paragraph MUST NOT have more loose lines than before, nor one looser than its loosest was, where a line is loose when its spaces are more than 1.5 times their own width, and MUST NOT end in a new short line, less than 3em. The heights of lines and the widths of letters stay. The steps MUST NOT be tried on a pair with the last page of the text, an empty page, a page before a break that the file asks for or before pages of another name, or a page with `align-content`, nor where the two text areas differ in height.

### 2.8 Pages on their side

<a id="page-sideways"></a>**page-sideways** · *paginator* · With `writing-mode: vertical-rl` or `sideways-rl` in `@page`, all the text of the page MUST be turned by a quarter clockwise, so that its lines run down and the first is on the right. With `sideways-lr` it is turned the other way. Columns, notes, tables, images and numbers of lines turn with it. The sheet, its margins and borders, and the margin boxes stay upright. A line is as long as the text area is high.

<a id="page-sideways-words"></a>**page-sideways-words** · *paginator* · Inside such a page, sides and sizes MUST be taken as they are when the text is held to be read: `margin-top` is above a paragraph, and `float: left` is at the left of a line. This differs from CSS Writing Modes, where they are of the sheet. `horizontal-tb` in the rule of a name makes its pages upright again.

## 3. Running heads

### 3.1 Strings with a name

```html valid-body
<div style="string-set: chapter 'Of old maps'"><p>The text of the chapter.</p></div>
```

<a id="string-write"></a>**string-write** · *writer* · `string-set` gives values to names, with a comma between two of them. A value is made of strings, `content()` or `content(text)`, and `counter()` of a counter of the document, with a counter style or with none. `page` and `pages` MUST NOT be in it.

<a id="string-value"></a>**string-value** · *paginator* · The value MUST be set at the first block of the element, on the page where the first line of that block is. `content()` is the text of the block, with no marker and no signs of notes. For an element that makes no block, it is empty, and is set at the next block. `counter()` is the value after the block itself was counted. A `string-set` in a footnote is not counted.

<a id="string-show"></a>**string-show** · *paginator* · `string(<name>)` in a margin box MUST show one of these, as in [CSS Generated Content for Paged Media 3](https://www.w3.org/TR/css-gcpm-3/#using-named-strings):

| Written | What is shown |
|---|---|
| `string(x)`, `string(x, first)` | The first value set on the page, and when none is, the last one before it |
| `string(x, start)` | The value set on the page, if its block opens the page, and otherwise the last one before it |
| `string(x, last)` | The last value set on the page or before it |
| `string(x, first-except)` | Nothing on a page where a value is set, and otherwise the last one before it |

### 3.2 A running element

<a id="running-write"></a>**running-write** · *writer* · An element that is a child of `body` MAY have `position: running(<name>)`. It then stands in no place in the text, and `content: element(<name>)`, alone, in a margin box shows it. It MAY hold blocks, tables and images, and MUST NOT hold notes, columns or page breaks. The margins of the page MUST be high enough for it.

<a id="running-place"></a>**running-place** · *paginator* · The element MUST be laid out at the width of the text of the page, and stand in the box by its `vertical-align`, after the `padding-top` and `padding-bottom` of the box. The margin does not grow for it. Where two elements have one name, the first MUST be shown.

<a id="running-values"></a>**running-values** · *paginator* · Inside it, a `span` MAY have `content: string(<name>)`, `counter(page)` or `counter(pages)`, and the value MUST be that of the page where the element is shown. `string()` on an element that is not inside a running one is not in the format.

<a id="running-hide"></a>**running-hide** · *writer* · A browser that does not know `position: running()` shows the element in the text. A file SHOULD hide it there with a rule of this form, which is allowed in this form alone: `@supports not (position: running(x)) { … { display: none } }`.

<a id="running-hide-read"></a>**running-hide-read** · *reader, paginator* · A program MUST pass over that rule and all that is in it.

## 4. Columns

<a id="columns-place"></a>**columns-place** · *writer* · `columns`, or `column-count`, MAY stand on an element that holds blocks. The element MUST NOT be in a table, in a note, or in another element with columns.

<a id="columns-width"></a>**columns-width** · *paginator* · The columns MUST be of one width: that of the element less the gaps, over their number. A `column-gap` of `normal` is 1em. The first column is on the side where the lines of the element start, also when paragraphs in it are of the other direction. The element is a context of its own: its margins stay outside, those of its blocks inside, and its first block keeps its top margin.

<a id="columns-widths"></a>**columns-widths** · *writer* · `--pagehtml-column-widths` MAY give each column its width, and the gap after it, in turns, in the order that the columns are filled. The number of lengths MUST be twice the number of columns less one.

<a id="columns-widths-fit"></a>**columns-widths-fit** · *paginator* · Those lengths MUST all grow or shrink in one proportion until they fill the width of the element. A paragraph that goes on into a column of another width is broken there by that width. A list with another number of lengths MUST be passed over, and reported.

<a id="columns-fill"></a>**columns-fill** · *paginator* · On each page, a column MUST be filled up to the height that is left on the page by the rules of a page end, and then the next. On the page where the element ends, the columns MUST be balanced: they get the lowest height in which all that is left fits, by the same rules. What comes after the element starts under the longest column.

<a id="columns-break"></a>**columns-break** · *paginator* · `break-before: column` MUST start a new column, and has no meaning outside of columns. `break-before: page` inside the element ends the page with no balance.

<a id="columns-rule"></a>**columns-rule** · *paginator* · `column-rule` MUST draw a line in the middle of the gap, which takes no place, between two columns that both have something in them, from the top of the columns to the end of the longest on that page. With no color it has the color of the text.

<a id="columns-stretch"></a>**columns-stretch** · *paginator* · With `align-content: space-between` on the element, a column that ends above the longest one of the page MUST be stretched until their last baselines are at one height. For a column that ends in a table or an image it is their bottom. Only the spaces before the paragraphs, headings and tables of the column grow, all by the same length, and not the one before its first block. When each would have to grow by more than `--pagehtml-gap-stretch-max`, the column MUST stay as it is. It MUST NOT be done on the page where the columns are balanced, before a forced page break, nor to a column that ends in a column break.

<a id="columns-notes"></a>**columns-notes** · *paginator* · Notes called from a column MUST stand at the bottom of the page, over its whole width. A table in a column MUST be laid out by the width of its column, or of the narrowest when they differ, and go on into the next column as it does into the next page, with its `thead`.

## 5. Tabs

<a id="tab-write"></a>**tab-write** · *writer* · A tab is the character U+0009 in a `span` with `white-space: pre` that has nothing in it but tabs. Text with a tab in it MUST have a `tab-size`, a length.

```html valid-body
<p style="tab-size: 36pt; --pagehtml-tab-stops: 200pt end dotted">Chapter one<span style="white-space: pre">&#9;</span>12</p>
```

<a id="tab-space"></a>**tab-space** · *reader, paginator* · Anywhere else a U+0009 is a space, as in [section 6.1 of the core](../core.md#61-white-space).

<a id="tab-stop"></a>**tab-stop** · *paginator* · The place of a stop MUST be measured from the edge of the column, or of the cell, on the side where the line starts, and not from the margin or the indent of the paragraph. The text after a tab goes to the first stop that is past the text before it. After the last stop they are at the multiples of `tab-size`. In a paragraph whose first line starts before the others, the place where the others start is a stop too.

<a id="tab-align"></a>**tab-align** · *paginator* · A stop aligns the text up to the next tab or the end of the line: `start`, which holds when nothing is written, starts at the stop, `end` ends at it, and `center` has its middle there. With `decimal`, the full stop or the comma that parts the fraction of the first number stands at the stop. A comma with exactly three digits after it parts thousands, and is not that sign. So does a full stop with three digits after it, when the number has more than one. A number with no fraction ends at the stop, and text with no number is as with `end`. Text that has no room before the stop starts at once, and its tab has no width.

<a id="tab-edge"></a>**tab-edge** · *paginator* · A stop past the end of the column MUST be taken to be at its end. A tab with no stop after it on the line fills the line, and the text goes on to the next. A line MAY be broken after a tab.

<a id="tab-fill"></a>**tab-fill** · *paginator* · `dotted`, `dashed` and `solid` fill the width of the tab with the characters `.`, `-` and `_` in its font, as many as go in whole, against the stop. They are no part of the text.

<a id="tab-justify"></a>**tab-justify** · *paginator* · In a justified line, only the spaces after its last tab are widened. A tab parts directions, as in UAX #9: the texts between tabs MUST stand in the direction of the paragraph.

## 6. Numbers in several levels

A list whose numbers are not of the form "1." is written with the counters of CSS. A heading can have such a number too.

```html valid
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="pagehtml" content="1">
<title>Numbers</title>
<style>
html { font-size: 11pt; line-height: 1.4; font-kerning: normal; }
body { counter-reset: part point; }
h2, p.point { display: list-item; list-style-position: inside; }
h2 { counter-increment: part; counter-set: point 0; }
h2::marker { content: counter(part, upper-roman) ". "; }
p.point { counter-increment: point; }
p.point::marker { content: counter(part) "." counter(point) " "; font-weight: bold; }
</style>
</head>
<body>
<h2>Maps</h2>
<p class="point">They are old.</p>
<p class="point">They are large.</p>
</body>
</html>
```

<a id="counter-write"></a>**counter-write** · *writer* · `counter-reset` MUST be on `body` alone. `counter-increment` and `counter-set` MAY be on any block. A level that starts anew under each number above it is written as `counter-set` on that level above.

<a id="counter-order"></a>**counter-order** · *paginator* · A counter belongs to the whole document. One that `counter-reset` does not name starts at 0. In the order of the file, each block first adds its `counter-increment` and then sets its `counter-set`. The depth of the elements MUST have no effect.

<a id="marker-write"></a>**marker-write** · *writer* · `::marker` MAY stand after a simple selector of an element with `display: list-item`. It MUST NOT have anything but `content`, properties of the font, and `color`. Its `content` is `normal`, `none`, or strings and `counter()`, one after the other.

<a id="marker-show"></a>**marker-show** · *paginator* · The marker MUST be what `content` says, in the look of the block but for what `::marker` says. `counter(list-item)` is the counter of an `ol`. With `none` there is no marker, and the block is still counted. With `normal`, or with nothing written, it is as in [list-marker](../core.md#list-marker).

<a id="marker-inside"></a>**marker-inside** · *paginator* · With `list-style-position: inside`, the marker MUST open the first line and the text follows it, with nothing added between them. A tab at the end of the `content` (`"\9"`) goes to the next stop, as in [section 5](#5-tabs). With `outside` it stands as in the core.

<a id="marker-text"></a>**marker-text** · *reader, paginator* · A marker is no part of the text of its block. An item with a number and no text is written with a `<br>`. A block with nothing in it is not drawn, and is counted.

## 7. Text around an image

<a id="float-write"></a>**float-write** · *writer* · `float: left` or `right` MAY be on an `img` in a paragraph, and in the text, outside of tables and notes, also on a `table` and on a `div` of paragraphs. Such a `div` MAY have a `width`. With none, it is as wide as its widest line would be with no breaks, up to the width of the column.

<a id="float-place"></a>**float-place** · *paginator* · What floats MUST stand at that side of the column. The top of an image is at the top of the line it is written in, and that of a table or a `div` at the top of the block after it. When another already stands there, it stands beside it, and when there is no room, under it. It MUST NOT stand higher than one that is before it in the file.

<a id="float-lines"></a>**float-lines** · *paginator* · The lines beside it, also those of later paragraphs, MUST have the width that is left. A line whose first word does not fit there goes down until it does. A table that does not float, and an element with columns, stand under all that floats. A paragraph with a line beside a float is broken line after line, since the room of each line depends on those above it.

<a id="float-percent"></a>**float-percent** · *paginator* · Percentages of what floats, in its width and in its margins at the sides, MUST be of the width of the whole column. So an image with lines above and under it, and none beside it, has margins that fill the line, such as `margin: 0 calc(50% - 40mm)` for an image of 80mm.

<a id="float-page"></a>**float-page** · *paginator* · A page MUST NOT cut what floats. When it does not fit, the line it is written in goes with it to the next page. A table or a `div` that is higher than the page MUST be laid out in the text, as if it did not float.

<a id="float-shape"></a>**float-shape** · *paginator* · `shape-outside` says where the lines may come nearer. With `inset(<top> <right> 0 <left>)`, lines above *top* from the top of its margin box MUST have the whole width, and the others come up to the sides that were moved in. With `polygon(…) content-box`, on an image, they come up to the shape, whose corners are measured on the image: a line keeps out of the shape in all of its height. The shape MUST NOT reach out of the margin box. No text stands in a hole of the shape.

<a id="float-both"></a>**float-both** · *paginator* · With `--pagehtml-wrap: both`, each line at the height of the float MUST go on at its other side: first the side where the paragraph starts and then the other, on one baseline. Each part is aligned by itself. A side narrower than 96px stays empty, and when both are, the text stands at the wider. The two parts are one line: a page MUST NOT end between them, and after a `br` or the end of a paragraph the text goes on at the next line.

## 8. Boxes at a place on the page

<a id="box-write"></a>**box-write** · *writer* · `position: absolute` MAY be on an `img` in a paragraph, and on a `div` of paragraphs in the text or in a running element. It MUST NOT be on another element, in a footnote, or on a `div` in a cell. Such a `div` MAY have a `width`, and with none it is as in [float-write](#float-write).

<a id="box-page"></a>**box-page** · *paginator* · Such an element takes no place, and lines do not keep away from it. An image MUST stand on the page of the line it is written in, and a `div` on the page of the block after it, or of the last block when there is none after it.

<a id="box-at"></a>**box-at** · *paginator* · `--pagehtml-place-x` and `--pagehtml-place-y` say where the edge of its border stands. The first word is what it is measured from: `column`, `paragraph` (the top of the paragraph), `margin` (the area between the margins) or `page` (the sheet). A length is from the left and from the top, whatever the direction of the text. `left`, `right`, `top`, `bottom` and `center` put it against that side or in the middle.

<a id="box-inside"></a>**box-inside** · *paginator* · What is measured from the paragraph and would go past the bottom of the sheet MUST be moved up until it does not. What goes past the edge of the sheet is not seen.

<a id="box-order"></a>**box-order** · *paginator* · An element with a `z-index` below 0 MUST be drawn behind the text, and any other in front of it. Among them the higher number is above, and among equals the later in the file. A running element, with all that is placed from it, is under the text of the page. `rotate` turns the element around its middle and MUST NOT change its place.

<a id="box-height"></a>**box-height** · *writer* · A box, floating or placed, MAY have a `min-height`, with `align-content` for the place of its text in that height, or a `height`. `height` MUST be written together with `overflow: hidden`, and `overflow: hidden` only with a `height`.

<a id="box-height-cut"></a>**box-height-cut** · *paginator* · What does not fit in a `height` MUST NOT be seen, also in the middle of a line.

<a id="box-flow"></a>**box-flow** · *paginator* · Boxes with `position: absolute`, a `height` and one name in `--pagehtml-flow` are one text. They MUST be filled in the order of the file, with whole lines. What does not fit in one goes on in the next, before the paragraphs of that one. The last has all the rest, also past its height. Text is broken by the width of the box that it is written in. Such boxes MUST NOT hold a table, a float or a box.

## 9. More on tables

<a id="caption-side"></a>**caption-side** · *paginator* · With `caption-side: bottom`, the caption MUST stand under its table, and on one page with its last row. A table that floats has no caption: its text MUST stand in the text of the document, and be reported.

<a id="table-fit"></a>**table-fit** · *paginator* · With `--pagehtml-table-fit: shrink`, a table whose smallest width is more than 0.5px wider than its place MUST be made to fit in this order:

1. The padding at the sides of each cell goes down to 1mm. A smaller one stays. When that is enough, the letters do not change.
2. The letters go down to the largest size that fits, in steps of a hundredth of their own, and not under the number after `shrink`, which is 0.6 when it is not written.
3. When it does not fit even so, it stays at that size, and is wider than the text.

<a id="table-fit-what"></a>**table-fit-what** · *paginator* · With the letters, the heights of lines, letter spacing, indents, tabs and the margins of the paragraphs in the cells MUST shrink too. Images, borders, lengths on `col`, and paddings above and below MUST NOT. A table in a cell shrinks with the outer one, by the property of the outer. The property has no effect with `table-layout: fixed`, on a table that floats, nor in a box.

<a id="table-sideways"></a>**table-sideways** · *paginator* · A table with `writing-mode: sideways-rl` or `sideways-lr` MUST be turned with its caption and its notes, as in [page-sideways](#page-sideways), and stand on pages of its own, where its width is the height of the text area. The text after it goes on to fill the page where it is written, and the table comes on the next page. Several such tables wait in their order. Text MUST NOT pass it over a page break. Sizes and sides inside it are as in [page-sideways-words](#page-sideways-words).

<a id="table-sideways-where"></a>**table-sideways-where** · *writer* · Such a table MUST be in the text itself: not in a cell, in columns, in a note or in a running element, and with no `float`. No cell in it has a `writing-mode`.

<a id="cell-sideways"></a>**cell-sideways** · *paginator* · In a cell with `writing-mode: vertical-rl` or `sideways-rl`, lines MUST run down with the first on the right, and with `sideways-lr` run up with the first on the left. All letters lie on their side. The cell is as wide as its lines are high. Its lines are as long as the `height` of its row allows, less the paddings, and with no `height` they are broken only at a `br`. A page MUST NOT cut such a cell.

## 10. More on notes

### 10.1 The line above the notes

<a id="note-line"></a>**note-line** · *paginator* · `@footnote` inside `@page` describes the line above the notes. `margin-top` is the space above it, `border-top` the line, and `padding-top` the space under it. What is not written stays as in [note-area](../core.md#note-area). The width of the line is as written, and is not rounded. With `border-top: none` there is no line, and the spaces stay.

<a id="note-line-clip"></a>**note-line-clip** · *paginator* · `border-top-clip`, or `border-clip`, says which parts of the line are drawn, from left to right: the first is, the second is not, and so on. A part is a length, a percentage of the width of the text, or an `fr` of what is left. `none` draws the whole width. So `4cm` is at the left, `0 1fr 4cm` at the right, and `0 1fr 4cm 1fr` in the middle.

<a id="note-line-words"></a>**note-line-words** · *paginator* · `content` in `@footnote`, a string or an `element()`, MUST stand on the line, which is cut around it and runs through the middle of its height. By default it stands in the middle of the part of the line that is drawn, or of the column when there is no line, and `text-align` moves it to an end. `padding-left` and `padding-right` are the spaces beside it, each half of the font size of `@footnote` when not written. Its height MUST be counted in the height of the notes. A page with no notes has neither.

### 10.2 How the notes stand

<a id="note-columns"></a>**note-columns** · *paginator* · `columns` in `@footnote` MUST set the notes in columns of one width, with `column-gap` between them, or the font size of `@footnote` when it is not written. The first is on the side where the first note starts. The notes fill them in order, and their area is the lowest that holds them all. The line above is over the whole width.

<a id="note-display"></a>**note-display** · *paginator* · `footnote-display` on a note says whether it starts a line. With `block`, it does. With `compact`, a note that is one line MUST stand after the note before it, on the same line, when there is room for all of it. With `inline`, a note of any length MUST go on from the line of the one before it, when that line has room for 4em at the least. Between two notes on a line there is 1em of the second, and the indent of its first line is not added.

<a id="note-display-alone"></a>**note-display-alone** · *paginator* · These start a line in any case: a note of several paragraphs or with a table, with a border or a marker, one that is centred or aligned to the end, and one whose direction or height of line is not that of the note before it.

<a id="note-float"></a>**note-float** · *paginator* · An element inside a line with `float: footnote` MUST be taken out of the line, and be a note of one paragraph, in its own look. In its place stands its number, counted among such elements in the file from 1, drawn as a `sup`. The note starts with that number, a full stop and a space. A longer note, or one with a sign of its own, is written as an `aside`. Inside a note `float: footnote` is not in the format.

<a id="note-restart"></a>**note-restart** · *paginator* · With `counter-reset: footnote` in an `@page` that has no selector, the numbers of the notes MUST start from 1 on every page, in the counter style of the first call, by the page where each call stands. The number at the start of the note changes with its call. A call that is no number, such as a star, stays. The numbers in the file stay as they are written.

### 10.3 Notes at the end

```html valid-body
<p>The text.<a href="#e1" role="doc-noteref"><sup>1</sup></a></p>
<section role="doc-endnotes"><h2>Notes</h2>
<ol style="list-style-type: none; margin: 0; padding: 0"><li id="e1"><sup>1</sup> The note.</li></ol></section>
```

<a id="endnote-write"></a>**endnote-write** · *writer* · A `section` with `role="doc-endnotes"` MUST hold one `ol`, and MAY have a heading before it. Each `li` of the `ol`, with an `id`, is a note, called as a footnote is. The number is written in both places. The section MUST NOT be in a cell, in a note or in a running element. There MAY be several, such as one at the end of each chapter.

<a id="endnote-place"></a>**endnote-place** · *reader, paginator* · Such notes are text in its place, and MUST stand where they are written, with no line above them. A note with no call is ordinary text, and MUST be reported.

## 11. The height of a line on the page

<a id="line-min"></a>**line-min** · *paginator* · A line that comes out lower than `--pagehtml-line-height-min` MUST grow to it, and what is added stands above the text. A higher line stays as it is.

<a id="line-fit"></a>**line-fit** · *paginator* · With `--pagehtml-line-height-fit`, the last line of a page or of a column fits when the part of its height that the property says fits: a number is of the font size, and a length is itself. The rest MAY go past the text area. The property MUST NOT count on a page with footnotes, in a cell, or for a line on a grid, and a value above the height of the line changes nothing.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (14): [page-name](#page-name), [string-write](#string-write), [running-write](#running-write), [running-hide](#running-hide), [columns-place](#columns-place), [columns-widths](#columns-widths), [tab-write](#tab-write), [counter-write](#counter-write), [marker-write](#marker-write), [float-write](#float-write), [box-write](#box-write), [box-height](#box-height), [table-sideways-where](#table-sideways-where), [endnote-write](#endnote-write)

**Reader** (4): [running-hide-read](#running-hide-read), [tab-space](#tab-space), [marker-text](#marker-text), [endnote-place](#endnote-place)

**Paginator** (67): [layout-report](#layout-report), [page-name-block](#page-name-block), [page-name-cascade](#page-name-cascade), [page-name-first](#page-name-first), [page-name-width](#page-name-width), [page-blank](#page-blank), [page-number-set](#page-number-set), [page-align](#page-align), [page-mirror](#page-mirror), [page-facing](#page-facing), [page-border](#page-border), [page-border-pattern](#page-border-pattern), [line-numbers](#line-numbers), [line-numbers-skip](#line-numbers-skip), [page-facing-limits](#page-facing-limits), [page-sideways](#page-sideways), [page-sideways-words](#page-sideways-words), [string-value](#string-value), [string-show](#string-show), [running-place](#running-place), [running-values](#running-values), [running-hide-read](#running-hide-read), [columns-width](#columns-width), [columns-widths-fit](#columns-widths-fit), [columns-fill](#columns-fill), [columns-break](#columns-break), [columns-rule](#columns-rule), [columns-stretch](#columns-stretch), [columns-notes](#columns-notes), [tab-space](#tab-space), [tab-stop](#tab-stop), [tab-align](#tab-align), [tab-edge](#tab-edge), [tab-fill](#tab-fill), [tab-justify](#tab-justify), [counter-order](#counter-order), [marker-show](#marker-show), [marker-inside](#marker-inside), [marker-text](#marker-text), [float-place](#float-place), [float-lines](#float-lines), [float-percent](#float-percent), [float-page](#float-page), [float-shape](#float-shape), [float-both](#float-both), [box-page](#box-page), [box-at](#box-at), [box-inside](#box-inside), [box-order](#box-order), [box-height-cut](#box-height-cut), [box-flow](#box-flow), [caption-side](#caption-side), [table-fit](#table-fit), [table-fit-what](#table-fit-what), [table-sideways](#table-sideways), [cell-sideways](#cell-sideways), [note-line](#note-line), [note-line-clip](#note-line-clip), [note-line-words](#note-line-words), [note-columns](#note-columns), [note-display](#note-display), [note-display-alone](#note-display-alone), [note-float](#note-float), [note-restart](#note-restart), [endnote-place](#endnote-place), [line-min](#line-min), [line-fit](#line-fit)
<!-- /generated -->
