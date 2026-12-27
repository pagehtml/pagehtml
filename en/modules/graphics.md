# PageHTML 1: Graphics

**Module `graphics` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module adds what is drawn and is not plain text: images that are cut, mirrored or toned, drawings in a small part of SVG, equations in MathML, letters with a shadow or an outline, and a frame around words. Each part is taken from a standard of the web, and the module says which part of it, so that a program can have all of it without a browser.

The module adds to [the core](../core.md), whose words, roles and rules hold here too. Where an image stands on the page, what flows beside it and how it is turned are of [the module `layout`](layout.md).

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Images](#2-images)
- [3. Drawings](#3-drawings)
- [4. Letters and words](#4-letters-and-words)
- [5. Equations](#5-equations)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Properties of CSS

<!-- generated: css -->
| Property | Where, and its values |
|---|---|
| `object-view-box` | elements: `none \| <view-box>` |
| `aspect-ratio` | elements: `auto \| <ratio>` |
| `scale` | elements: `none \| <mirror>` |
| `opacity` | elements: `<share>` |
| `filter` | elements: `none \| <tone>` |
| `text-shadow` | elements: `<shadows>` |
| `-webkit-text-stroke` | elements: `<stroke>` |
| `outline` | elements: `<outline>` |
| `outline-width` | elements: `thin \| medium \| thick \| <length [0,∞]>` |
| `outline-style` | elements: `<line-style>` |
| `outline-color` | elements: `<color>` |
<!-- /generated -->

### 1.2 Elements

<!-- generated: elements -->
`math`, `mrow`, `mi`, `mn`, `mo`, `mtext`, `ms`, `mspace`, `mfrac`, `msqrt`, `mroot`, `msub`, `msup`, `msubsup`, `munder`, `mover`, `munderover`, `mmultiscripts`, `mprescripts`, `mtable`, `mtr`, `mtd`, `mstyle`, `mpadded`, `mphantom`, `menclose`, `merror`, `semantics`, `annotation`, `annotation-xml`
<!-- /generated -->

### 1.3 Attributes

<!-- generated: attributes -->
| Attribute | On | Values |
|---|---|---|
| `display` | `math` |  |
| `displaystyle` | `math` |  |
| `alttext` | `math` |  |
| `xmlns` | `math` |  |
| `data-pagehtml-art` | `textPath` |  |
<!-- /generated -->

It also adds one kind of image to `src`, `data:image/svg+xml`.

### 1.4 Kinds of values

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<length>` | `a number and a unit (px pt pc mm cm in q em rem), or 0` |
| `<color>` | `a name, #hex, rgb(), hsl(), or a name of the theme` |
| `<share>` | `0 to 1, or a percentage` |
| `<line-style>` | `the styles of the lines of a border` |
| `<view-box>` | `inset() in lengths or percentages` |
| `<ratio>` | `<number> [ / <number> ]?` |
| `<mirror>` | `1 or -1, once or twice` |
| `<tone>` | `grayscale() brightness()` |
| `<shadows>` | `none \| [ <length>{2,3} <color>? ]#` |
| `<stroke>` | `0 \| <length> <color>?` |
| `<outline>` | `<line-width> \|\| <line-style> \|\| <color>` |
<!-- /generated -->

### 1.5 Without the module

A program without this module shows an image whole, in its own colors and proportions. In place of a drawing it shows its `alt`. Of an equation it shows the letters, one after the other. Letters have no effects, and words no frame.

## 2. Images

<a id="image-only"></a>**image-only** · *writer* · `object-view-box`, `aspect-ratio`, `scale`, `opacity` and `filter` MUST NOT be applied to any element but `img`.

```html valid-body
<p><img alt="A leaf" style="object-view-box: inset(0 25% 0 0); filter: grayscale(1)"
  src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='40' height='20'/%3E"></p>
```

<a id="image-cut"></a>**image-cut** · *paginator* · `object-view-box: inset(…)` MUST cut from each side of the image the length that is written, in the order top, right, bottom, left. A percentage is of the image's own width or height, and a length is in pixels of the image. What is left counts as the whole image: its size is the natural size, and its proportions are the natural ones.

<a id="image-ratio"></a>**image-ratio** · *paginator* · When only one of `width` and `height` is written, the other MUST be computed from `aspect-ratio`, if it is written, and not from the proportions of the image. The image is then stretched to that box.

<a id="image-mirror"></a>**image-mirror** · *paginator* · `scale: -1 1` MUST draw the image mirrored from left to right, `scale: 1 -1` from top to bottom, and `-1` alone both ways. Its place does not change.

<a id="image-tone"></a>**image-tone** · *paginator* · `filter` and `opacity` MUST be applied to the image together with its border: first `grayscale()`, then `brightness()`, and then `opacity`. They are applied to a drawing as to any image, and they change no place.

## 3. Drawings

A drawing is an `img` whose `src` is a `data:` URL of `image/svg+xml`. It has the size, the place and the turn of any image.

<a id="drawing-parts"></a>**drawing-parts** · *writer* · A drawing MUST have no elements and no attributes but these. The colors and the lines are attributes, and there is no `style`.

| Elements | Attributes of their own |
|---|---|
| `svg` | `viewBox`, `width`, `height`, `preserveAspectRatio` |
| `g`, `defs` | none. In `defs` there are only `path` elements |
| `path` | `d` |
| `line` | `x1`, `y1`, `x2`, `y2` |
| `polyline`, `polygon` | `points` |
| `rect` | `x`, `y`, `width`, `height`, `rx`, `ry` |
| `circle` | `cx`, `cy`, `r` |
| `ellipse` | `cx`, `cy`, `rx`, `ry` |
| `image` | `x`, `y`, `width`, `height`, `preserveAspectRatio`, and `href`, which is a `data:` URL of `image/png` or `image/jpeg` |
| `text` | `x`, `y` |
| `textPath` | `href`, `startOffset`, `data-pagehtml-art` |
| `title`, `desc`, `metadata` | not drawn |
| on any of them | `transform`, `fill`, `stroke`, `fill-opacity`, `stroke-opacity`, `opacity`, `color`, `fill-rule`, `stroke-width`, `stroke-dasharray`, `stroke-linecap`, `stroke-linejoin`, `font-size`, `font-family`, `font-weight`, `font-style`, `text-anchor`, `direction` |
| on any of them, with nothing to draw | `id`, `class`, `role`, `version`, `xmlns`, and names that begin with `xmlns:`, `xml:`, `data-` or `aria-` |

`fill` and `stroke` are a color or `none`: there are no gradients and no patterns.

<a id="drawing-size"></a>**drawing-size** · *paginator* · The natural size of a drawing is its `width` and `height`. When only one is written, the other MUST follow from the proportions of the `viewBox`, and when none is, the size is that of the `viewBox`. With `preserveAspectRatio="none"` the drawing is stretched to its box, and with any other value it stands whole in the middle of the box.

<a id="drawing-safe"></a>**drawing-safe** · *reader, paginator* · A program that draws a drawing MUST NOT run code that is in it, and MUST NOT load anything from outside it.

<a id="drawing-rest"></a>**drawing-rest** · *paginator* · When some of a drawing is not allowed, it MUST be reported. The size of the drawing stays, and the rest of it MUST be drawn. An element that is not allowed MAY be left out, with all that is in it, and so MAY an attribute.

<a id="drawing-words"></a>**drawing-words** · *paginator* · A `text` is one line, and its baseline begins at `x` and `y`. `text-anchor` MUST be taken by the direction of the text: with `direction="rtl"`, `start` is its right end.

<a id="drawing-path"></a>**drawing-path** · *paginator* · A `text` whose only content is a `textPath` MUST be drawn along the `path` that its `href` names, which stands in a `defs` of the same drawing. Each letter stands with the middle of its width on the path, turned as the path goes there, and marks go with their letter. A letter past the end of the path is not drawn.

<a id="drawing-art"></a>**drawing-art** · *editor* · `data-pagehtml-art` is `arch`, `valley`, `wave` or `circle`. It says which shape the path of the words was made from, so that an editor can make it again when the words change. It MUST NOT change how the drawing looks.

## 4. Letters and words

<a id="letter-order"></a>**letter-order** · *paginator* · The shadows of `text-shadow` MUST be drawn under the letters, the first of them on top. The line of `-webkit-text-stroke` is drawn over the fill of the letter, half of it inside the edge of the letter and half outside. With `color: transparent` the letter is hollow.

<a id="letter-place"></a>**letter-place** · *paginator* · Shadows and the line around letters MUST take no place: a line ends where it would end without them.

<a id="words-frame"></a>**words-frame** · *paginator* · `outline` on a `span` MUST be drawn as a frame around its words, as high as their background, and take no place. Spans that follow each other on a line with the very same frame have one frame together. A span that goes on to another line has a whole frame on each line.

## 5. Equations

An equation is a `math` element in a paragraph, written in MathML Core.

<a id="equation-parts"></a>**equation-parts** · *writer* · In a `math` element there MUST be no elements but those of [section 1.2](#12-elements), and no attributes but `display`, `displaystyle`, `scriptlevel`, `mathvariant`, `form`, `stretchy`, `symmetric`, `largeop`, `movablelimits`, `lspace`, `rspace`, `minsize`, `maxsize`, `accent`, `accentunder`, `linethickness`, `width`, `height`, `depth`, `voffset`, `columnalign`, `notation`, `alttext`, `encoding`, `xmlns` and `dir`. `menclose`, `notation` and `columnalign` are from MathML 3: Core has no other way to frame a part or to align a column.

```html valid-body
<p>Half of it is <math><mfrac><mn>1</mn><mn>2</mn></mfrac></math>.</p>
```

<a id="equation-character"></a>**equation-character** · *paginator* · An equation MUST be one character of its paragraph, as an image is. No line ends inside it, and it stands with its baseline on that of the line.

<a id="equation-look"></a>**equation-look** · *paginator* · An equation MUST have the size and the color of the text around it. That the text is bold or slanted MUST NOT change it: in an equation such letters have another meaning, and they are written in it.

<a id="equation-large"></a>**equation-large** · *paginator* · With `displaystyle="true"` on the `math`, the equation MUST be set large: fractions in full size, and limits above and below a sum. `display="block"` says the same, and does not begin a line. An equation on a line of its own is a paragraph with nothing else in it, and stands as the `text-align` of the paragraph says.

<a id="equation-direction"></a>**equation-direction** · *paginator* · An equation MUST go from left to right, also in a paragraph that goes from right to left. Words of another direction are written in an `mtext`.

<a id="equation-wide"></a>**equation-wide** · *paginator* · An equation wider than the line MUST be made smaller until it fits.

<a id="equation-font"></a>**equation-font** · *paginator* · An equation MUST be set in a font that has the numbers of mathematics (the table `MATH` of OpenType), when the file or the program has one, and not in that of the paragraph. A letter it does not have is taken from the font of the paragraph.

<a id="equation-said"></a>**equation-said** · *reader, paginator* · Where the text of a paragraph is said again, as in a running head, an equation MUST be said in words on one line, such as `(a+b)/2`. A reader that shows no equations SHOULD say its `alttext`, and those words when there is none.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (3): [image-only](#image-only), [drawing-parts](#drawing-parts), [equation-parts](#equation-parts)

**Reader** (2): [drawing-safe](#drawing-safe), [equation-said](#equation-said)

**Paginator** (19): [image-cut](#image-cut), [image-ratio](#image-ratio), [image-mirror](#image-mirror), [image-tone](#image-tone), [drawing-size](#drawing-size), [drawing-safe](#drawing-safe), [drawing-rest](#drawing-rest), [drawing-words](#drawing-words), [drawing-path](#drawing-path), [letter-order](#letter-order), [letter-place](#letter-place), [words-frame](#words-frame), [equation-character](#equation-character), [equation-look](#equation-look), [equation-large](#equation-large), [equation-direction](#equation-direction), [equation-wide](#equation-wide), [equation-font](#equation-font), [equation-said](#equation-said)

**Editor** (1): [drawing-art](#drawing-art)
<!-- /generated -->
