# PageHTML 1: Print

**Module `print` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module adds what a printing house needs and a screen does not: how far color goes past the edge of the sheet, the inks of a color, and which two images are one image over two facing pages. It also says how a file is made ready to be printed by a program that knows nothing of this format.

The module adds to [the core](../core.md), whose words, roles and rules hold here too.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Past the edge of the sheet](#2-past-the-edge-of-the-sheet)
- [3. Inks](#3-inks)
- [4. One image over two pages](#4-one-image-over-two-pages)
- [5. Printing without a paginator](#5-printing-without-a-paginator)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Properties of CSS

<!-- generated: css -->
| Property | Where, and its values |
|---|---|
| `bleed` | `@page`: `auto \| <length [0,∞]>` |
<!-- /generated -->

It also adds properties to `:root`, one for each color that has inks: `--pagehtml-ink-` and the six digits of the color.

### 1.2 Attributes

<!-- generated: attributes -->
| Attribute | On | Values |
|---|---|---|
| `data-pagehtml-fit` | `table` | `<fit-share>` |
| `data-pagehtml-print` | `style` |  |
| `data-pagehtml-spread` | `img` |  |
<!-- /generated -->

### 1.3 Kinds of values

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<length>` | `a number and a unit (px pt pc mm cm in q em rem), or 0` |
| `<fit-share>` | `a number above 0, 1 at most` |
<!-- /generated -->

### 1.4 Without the module

A program without this module has the same pages, and shows them the same on a screen. What it makes for a printing house has no bleed, and its inks are what a conversion of the colors gives.

## 2. Past the edge of the sheet

<a id="bleed-size"></a>**bleed-size** · *paginator* · The `size` of a page is its size after it is cut. `bleed` MUST NOT change the pages, nor how they look on a screen. `auto` is 0.

<a id="bleed-print"></a>**bleed-print** · *paginator* · In a file for a printing house, the background of the page and all that the file puts past the edge MUST be printed as far as `bleed` past each side of the page. Marks for cutting are not said in the file: each printing house wants its own.

<a id="bleed-reach"></a>**bleed-reach** · *writer* · An image that should reach the edge of the sheet SHOULD go past it by the length of `bleed`, for example with `--pagehtml-place-x: page -3mm`. Otherwise a cut that is a little off leaves a white line.

## 3. Inks

<a id="ink-write"></a>**ink-write** · *writer* · The inks of a color are written on `:root`, as in `--pagehtml-ink-cc0000: device-cmyk(0 1 1 0.1)`. The name MUST end in the six digits of the color, in small letters. The value MUST be `device-cmyk()` with cyan, magenta, yellow and black, each from 0 to 1 or from 0% to 100%, and with no transparency. A gray, black or white MUST NOT have such a line.

```html valid
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="pagehtml" content="1">
<title>Red in known inks</title>
<style>
:root { --pagehtml-ink-cc0000: device-cmyk(0 1 1 0.1); }
html { line-height: 1.5; font-kerning: none; }
h1 { color: #cc0000; }
</style>
</head>
<body><h1>Red</h1></body>
</html>
```

<a id="ink-use"></a>**ink-use** · *paginator* · In a file that is printed in four colors, a color that has inks MUST be printed in them wherever it is, also when it comes from the theme or from a shade of it. On a screen, and in a file that is not printed so, the color is the one that is written.

<a id="ink-gray"></a>**ink-gray** · *paginator* · In a file that is printed in four colors, grays and black MUST be printed in black ink alone. Any other color that has no inks written is converted by the color profile of the printing house.

## 4. One image over two pages

<a id="spread-two"></a>**spread-two** · *writer* · An image over two facing pages is written twice, whole each time, once on each page. Both have the same size and the same `--pagehtml-place-y`, measured from the page, and their `--pagehtml-place-x`, measured from the page, differ by the width of the page. `data-pagehtml-spread` says that the two are one. The same name MUST stand on two images, no more and no less.

<a id="spread-draw"></a>**spread-draw** · *paginator* · `data-pagehtml-spread` MUST NOT change where an image is or how it looks.

<a id="spread-edit"></a>**spread-edit** · *editor* · An editor that moves or resizes one of the two SHOULD do the same to the other, and SHOULD warn when they no longer stand on facing pages.

## 5. Printing without a paginator

A program that does not know this format prints the file as any page of the web. A table that was to be made smaller or turned is then cut at the edge of the sheet, and text is lost. Rules in `@media print` keep it whole.

<a id="media-write"></a>**media-write** · *writer* · A file with a table that is wider than the text SHOULD have rules for it in `@media print`. What is in there is any CSS, and is not bound to the lists of this format. A file that is written by hand can have `@media print { table { overflow-wrap: anywhere } }`.

<a id="media-skip"></a>**media-skip** · *reader, paginator* · A program that knows this format MUST pass over `@media print` and all that is in it.

<a id="fit-write"></a>**fit-write** · *editor* · `data-pagehtml-fit` on a `table` is the part of its size in which it fits the width of the text, above 0 and at most 1. The rules of print can address it. A program that saves the file MUST write it again or take it off, and the same for the rules it wrote, which stand in a `style` element with `data-pagehtml-print`.

<a id="fit-skip"></a>**fit-skip** · *reader, paginator* · A reader MUST NOT take a size from `data-pagehtml-fit`: the table is as the other rules make it.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (4): [bleed-reach](#bleed-reach), [ink-write](#ink-write), [spread-two](#spread-two), [media-write](#media-write)

**Reader** (2): [media-skip](#media-skip), [fit-skip](#fit-skip)

**Paginator** (7): [bleed-size](#bleed-size), [bleed-print](#bleed-print), [ink-use](#ink-use), [ink-gray](#ink-gray), [spread-draw](#spread-draw), [media-skip](#media-skip), [fit-skip](#fit-skip)

**Editor** (2): [spread-edit](#spread-edit), [fit-write](#fit-write)
<!-- /generated -->
