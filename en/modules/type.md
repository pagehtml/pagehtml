# PageHTML 1: Type

**Module `type` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module says how the lines of a text are made with more care than the core asks: how lines are chosen and filled, where words are divided, what hangs out of a line, on what grid lines stand, and what letters look like. It has what Chinese and Japanese need, joined Arabic letters that grow, and Hebrew numbers that do not read as an ill word. Most of it is CSS, with one meaning chosen where CSS leaves a choice.

The module adds to [the core](../core.md), whose words, roles and rules hold here too. Where a rule here says otherwise than one of the core, the one here holds for text that uses its property.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Which words are in a line](#2-which-words-are-in-a-line)
- [3. Filling a line](#3-filling-a-line)
- [4. Dividing words](#4-dividing-words)
- [5. Punctuation that hangs](#5-punctuation-that-hangs)
- [6. The height of lines, and a grid](#6-the-height-of-lines-and-a-grid)
- [7. Letters](#7-letters)
- [8. Chinese and Japanese](#8-chinese-and-japanese)
- [9. Hebrew numbers](#9-hebrew-numbers)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Properties of CSS

<!-- generated: css -->
| Property | Where, and its values |
|---|---|
| `text-transform` | elements, `@page`, margin boxes, `@footnote`: `none \| uppercase` |
| `font-variant-caps` | elements, `@page`, margin boxes, `@footnote`: `normal \| small-caps` |
| `font-variant-ligatures` | elements, `@page`, margin boxes, `@footnote`: `<ligatures>` |
| `font-variant-numeric` | elements, `@page`, margin boxes, `@footnote`: `<figures>` |
| `font-feature-settings` | elements, `@page`, margin boxes, `@footnote`: `<stylistic-sets>` |
| `text-align-last` | elements: `auto \| justify \| center` |
| `text-justify` | elements: `auto \| inter-word \| inter-character` |
| `text-autospace` | elements: `<autospace>` |
| `hanging-punctuation` | elements: `<hanging>` |
| `word-break` | elements: `normal \| break-all` |
| `overflow-wrap` | elements: `normal \| break-word` |
| `line-break` | elements: `auto \| anywhere` |
| `hyphens` | elements: `manual \| auto \| none` |
| `hyphenate-limit-lines` | elements: `no-limit \| <integer [1,∞]>` |
| `hyphenate-limit-zone` | elements: `<length [0,∞]>` |
| `line-height-step` | elements: `<length [0,∞]>` |
| `line-snap` | elements: `none \| baseline` |
| `line-grid` | elements: `match-parent \| create` |
| `text-emphasis-style` | elements: `<emphasis-marks>` |
| `text-emphasis-position` | elements: `<emphasis-position>` |
| `text-decoration-style` | elements: `<decoration-style>` |
| `text-decoration-color` | elements: `<color>` |
| `text-decoration-thickness` | elements: `<decoration-thickness>` |
| `text-decoration-skip-spaces` | elements: `<decoration-skip>` |
<!-- /generated -->

### 1.2 Properties of this format

<!-- generated: own -->
| Property | Values | Initial | Inherited | On |
|---|---|---|---|---|
| `--pagehtml-letter-width` | `none \| <percentage [1,600]>`<br>`none \| <percentage [1,600]>`<br>`none \| <percentage [1,600]>`<br>`none \| <percentage [1,600]>` | `none` | yes | text |
| `--pagehtml-line-breaking` | `optimal \| greedy` | `optimal` | yes | justified paragraphs |
| `--pagehtml-word-space-min` | `auto \| <shrink-share>` | `auto` | yes | justified lines |
| `--pagehtml-word-space-max` | `none \| <positive-length>` | `none` | yes | justified lines |
| `--pagehtml-letter-space-max` | `none \| <length [0,∞]>` | `none` | yes | justified lines |
| `--pagehtml-last-line-min` | `none \| <positive-length>` | `none` | yes | paragraphs |
| `--pagehtml-hanging-part` | `auto \| <percentage [0,100]>` | `100%` | yes | lines with hanging-punctuation |
| `--pagehtml-hyphenate-caps` | `auto \| none` | `auto` | yes | paragraphs |
| `--pagehtml-kashida` | `none \| low \| medium \| high` | `none` | yes | justified lines |
<!-- /generated -->

It also adds one property to `:root`, `--pagehtml-hebrew-numbers`: `none`, which is what holds when it is not written, or `clean`.

### 1.3 Elements

<!-- generated: elements -->
`ruby`, `rt`
<!-- /generated -->

### 1.4 Kinds of values

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<length>` | `a number and a unit (px pt pc mm cm in q em rem), or 0` |
| `<percentage>` | `a number and %` |
| `<integer>` | `a whole number` |
| `<color>` | `a name, #hex, rgb(), hsl(), or a name of the theme` |
| `<positive-length>` | `a length above 0` |
| `<shrink-share>` | `a percentage above 0, 100% at most` |
| `<ligatures>` | `normal \| none \| [ [no-]common-ligatures \|\| [no-]discretionary-ligatures \|\| [no-]historical-ligatures \|\| [no-]contextual ]` |
| `<figures>` | `normal \| [ [ lining-nums \| oldstyle-nums ] \|\| [ proportional-nums \| tabular-nums ] ]` |
| `<stylistic-sets>` | `normal \| "ss01" … "ss20", with a comma between them` |
| `<decoration-style>` | `solid \| double \| dotted \| dashed \| wavy` |
| `<decoration-thickness>` | `auto \| <length> \| <percentage>` |
| `<decoration-skip>` | `none \| all` |
| `<autospace>` | `normal \| no-autospace \| [ ideograph-alpha \|\| ideograph-numeric ]` |
| `<hanging>` | `none \| [ first \|\| [ force-end \| allow-end ] \|\| last ]` |
| `<emphasis-marks>` | `none \| dot \| open circle \| sesame` |
| `<emphasis-position>` | `[ over \| under ] && right?` |
<!-- /generated -->

### 1.5 Without the module

A program without this module shows the same text. Its lines may end elsewhere, spaces may be wider, words may go past the end of a line, and letters have their common look. Of a `ruby` it shows both texts, one after the other.

## 2. Which words are in a line

A justified line is made in two steps. First its end is chosen, and then what is left of the line is filled. The rules of this section are of the first step, and those of [section 3](#3-filling-a-line) of the second.

<a id="lines-greedy"></a>**lines-greedy** · *paginator* · With `--pagehtml-line-breaking: greedy`, each line of a justified paragraph MUST take all the words that fit, one line after the other, as in a paragraph that is not justified.

<a id="lines-optimal"></a>**lines-optimal** · *paginator* · With `optimal`, the lines of a justified paragraph MUST be chosen together, for the whole paragraph, by the way of Knuth and Plass: a space may stretch by half of its width and shrink by a third at the cost of one, and more costs more. A hyphen costs, and two in a row cost more. This is how lines are chosen, and no limit on how wide a space comes out. Between two choices that are as good, the paginator MAY take either.

<a id="space-min"></a>**space-min** · *paginator* · `--pagehtml-word-space-min` is the part of its width to which a space may shrink in a justified line. With `greedy`, one more word MUST be taken into a line when it fits with the spaces shrunk so, and the spaces then shrink only as much as is needed. `auto` is two thirds with `optimal`, and `100%` with `greedy`.

<a id="last-line"></a>**last-line** · *paginator* · When the last line of a paragraph is shorter than `--pagehtml-last-line-min`, the paragraph SHOULD be broken again, all of it together, so that the last line is longer. A length above that of the line counts as the line.

<a id="last-line-limits"></a>**last-line-limits** · *paginator* · The new lines MUST be taken only when the last is longer than it was, there are no more lines than there were, no more loose lines, and none looser than the loosest was. A line is loose when its spaces are more than 1.5 times their own width. In a paragraph that is not justified, they are the spaces that would fill the line. It MUST NOT be done in a paragraph of one line or with a tab. After a `br` only the lines that follow it are broken again.

<a id="word-break-all"></a>**word-break-all** · *paginator* · With `word-break: break-all`, there MUST be an opportunity to end a line between any two letters or digits, with no hyphen. Punctuation stays with what it is beside. With `line-break: anywhere`, there MUST be one between any two characters, also before punctuation.

<a id="word-wide"></a>**word-wide** · *paginator* · With `overflow-wrap: break-word`, a word that does not fit in a whole line MUST be divided where the line ends, with no hyphen, and at least one letter with its marks on each line. It first goes to a line of its own, and is divided only if it does not fit there. Beside a float it goes down and is not divided. The smallest width of a column in a table stays as with `normal`.

## 3. Filling a line

<a id="fill-order"></a>**fill-order** · *paginator* · What is left of a justified line MUST be given to what the file asks for, in this order, each taking from what the one before left: kashidas ([fill-kashida](#fill-kashida)), room between letters up to the limits of [fill-limit](#fill-limit), and spaces. With `text-justify: inter-character`, [fill-letters](#fill-letters) comes in place of all of them, and it is the only one that fills a line with no space in it. A line with a tab is filled only as [the module `layout`](layout.md#5-tabs) says.

<a id="fill-letters"></a>**fill-letters** · *paginator* · With `text-justify: inter-character`, what is left MUST be shared equally after every letter, sign and space, but for the last of the line. Letters that join, as in Arabic, and what stands on them, get nothing. Letters that get room MUST NOT be joined into ligatures. The line is chosen with spaces at their own width.

<a id="fill-limit"></a>**fill-limit** · *paginator* · With both `--pagehtml-word-space-max` and `--pagehtml-letter-space-max`, a line whose spaces would come out wider than the first MUST get room after its letters, the same after each, until the spaces are down to it or the room is up to the second. What is still left goes to the spaces, so that the line is full. The width of a space here is all of it: its own, what filling adds, and the room after it. With one of the two alone there is no limit. Letters that join get no room.

<a id="fill-kashida"></a>**fill-kashida** · *paginator* · With `--pagehtml-kashida`, whole kashidas (U+0640) from the font of the letters MUST be drawn in Arabic words of a justified line: `low` gives them up to 30% of what is left, `medium` 60%, and `high` all of it. The rest goes to the spaces. In a font with no such character there are none. They are no part of the text.

<a id="fill-kashida-place"></a>**fill-kashida-place** · *paginator* · A word has one place for them, the first of these that it has: after seen or sad; before teh marbuta, heh or dal at its end; before alef, tah, lam or kaf at its end; before reh or yeh at its end, after a letter with a tooth; before waw, ain, qaf or feh at its end; before any other letter at its end.

<a id="fill-last"></a>**fill-last** · *paginator* · `text-align-last` is about the last line of a block and every line that ends in a `br`. With `justify`, such a line of a justified block MUST be filled too. With `center`, it MUST stand in the middle at its own width, whatever `text-align` is. The last line of a page is not such a line when the block goes on.

## 4. Dividing words

<a id="hyphen-none"></a>**hyphen-none** · *paginator* · With `hyphens: none`, a word MUST NOT be divided at a soft hyphen.

<a id="hyphen-auto"></a>**hyphen-auto** · *paginator* · With `hyphens: auto`, a word of text whose `lang` is English MAY be divided also where the patterns of Liang for British English say. It MUST have six letters or more, with two at the least before the hyphen and three after it. An address, a word with a digit, and a word with a hyphen of its own MUST NOT be divided so. In every other language, and with no `lang`, `auto` MUST be as `manual`.

<a id="hyphen-limits"></a>**hyphen-limits** · *paginator* · No more lines in a row than `hyphenate-limit-lines` says MUST end in a hyphen that is drawn. A word MUST NOT be divided when, without its first part, the line would lack `hyphenate-limit-zone` or less. A word that has the line for itself, and would go past its end, is divided all the same. With `--pagehtml-hyphenate-caps: none`, a word all in capitals MUST NOT be divided. All of these hold at a soft hyphen too.

## 5. Punctuation that hangs

<a id="hang-what"></a>**hang-what** · *paginator* · With `force-end` in `hanging-punctuation`, a full stop or a comma at the end of a line MUST stand out of it, also one of Arabic, Chinese or Japanese. With `first`, an opening bracket or quotation mark at the start of the first line does, and with `last` a closing one at the end of the last line. Only the outermost sign of a line hangs, and only when it is drawn at its edge.

<a id="hang-width"></a>**hang-width** · *paginator* · The end of a line MUST be chosen and the line filled by its width without the part that is out. `--pagehtml-hanging-part` is the part of the width of the sign that stands out. With `auto` it is by the sign, and other signs than those above hang as well:

| Sign | Out of the line |
|---|---|
| Full stop, comma, geresh, apostrophe | 70% |
| Hyphen, maqaf, the hyphen of a divided word, gershayim, quotation marks | 50% |
| Colon, semicolon, sof pasuq | 40% |
| The full stop and the comma of Chinese and Japanese | 100% |
| Brackets, and all others | 0 |

<a id="hang-not"></a>**hang-not** · *paginator* · Nothing hangs in a line that is centred, in a line with a tab, or in a margin box. In a cell, a sign MUST NOT pass the padding.

<a id="hang-allow"></a>**hang-allow** · *paginator* · With `allow-end`, a sign U+3001, U+3002, U+FF0C or U+FF0E, or its narrow or small form, that has no room at the end of its line MUST stand out of it, and MUST NOT go down with the letter before it. One that has room stays in the line. Signs of other scripts do not hang so.

## 6. The height of lines, and a grid

<a id="step-line"></a>**step-line** · *paginator* · A line whose height is not a multiple of `line-height-step` MUST grow to the next one, half of it above the text and half under it. The spaces between blocks stay.

<a id="grid-place"></a>**grid-place** · *paginator* · `line-grid: create` makes a grid, and `line-snap: baseline` puts the baseline of each line on it. A step of the grid is the line height of the element that makes it, and the baseline in a step is that of its font. With no `line-grid: create`, the grid is that of `html`. It MUST start at the top of the text of every page, so that all columns and pages share it.

<a id="grid-snap"></a>**grid-snap** · *paginator* · The space before a block MUST grow, and never shrink, until its first line is on the grid. A line takes a whole number of steps, and one that is up to a quarter of a step more than that number takes no more. The first line of a page or of a column stands on the grid. A block with `line-snap: none` keeps its own line height, and the block after it comes back to the grid.

<a id="grid-not"></a>**grid-not** · *paginator* · Notes, cells, floating boxes, margin boxes, and an image alone in its paragraph MUST NOT be put on the grid.

## 7. Letters

### 7.1 Forms and widths

<a id="form-caps"></a>**form-caps** · *paginator* · `text-transform: uppercase` MUST draw every letter as its capital, by the rules of the language. `font-variant-caps: small-caps` MUST draw every small letter as its capital at 80% of the size, also when the font has small capitals of its own. With both, all are capitals of full size.

<a id="form-text"></a>**form-text** · *reader, editor* · The text of the file stays as it is written, whatever `text-transform` and `font-variant-caps` say. A reader MUST give it so.

<a id="form-width"></a>**form-width** · *paginator* · `--pagehtml-letter-width` MUST multiply the width of each letter and each space, and not the height. `letter-spacing` is added after that, as it is written. Lines are chosen by the new widths.

<a id="form-features"></a>**form-features** · *paginator* · `font-variant-ligatures`, `font-variant-numeric` and `font-feature-settings` MUST choose glyphs that the font has, and the widths are those of the glyphs. A font without the form stays as it is. `none` and `no-common-ligatures` MUST NOT part joined Arabic letters.

### 7.2 Lines on letters

<a id="deco-line"></a>**deco-line** · *paginator* · `text-decoration-style`, `-color` and `-thickness` say how the lines of `text-decoration-line` are drawn. With no color, a line MUST have the color of the text, and with no thickness that of the font. With `text-decoration-skip-spaces: all` a line MUST NOT be drawn under spaces. An underline and a line through the text can have looks of their own, as one element in another. No such line takes place.

<a id="emphasis-marks"></a>**emphasis-marks** · *paginator* · `text-emphasis-style` MUST draw a mark at every letter and digit, and none at spaces and punctuation, in the color of the text. The middle of the mark is one font size above the baseline, or 0.3 of it under the baseline with `under`. The marks take no place, and the line does not grow.

### 7.3 Text above a word

```html valid-body
<p>The <ruby>重点<rt>zhòngdiǎn</rt></ruby> of the text.</p>
```

<a id="ruby-write"></a>**ruby-write** · *writer* · A `ruby` MUST have one `rt`, which is its last child and holds text alone.

<a id="ruby-read"></a>**ruby-read** · *reader* · The text of an `rt` is no part of the text of its paragraph, and a reader that knows this module MUST NOT join it to it. A reader SHOULD take also `rp`, and several pairs in one `ruby`.

<a id="ruby-draw"></a>**ruby-draw** · *paginator* · The text of the `rt` MUST be drawn above the word, at half the size of its first letter and in its font, weight and color, whatever the file says on the `rt`. The line grows for it. A line MUST NOT end inside the word under it.

<a id="ruby-width"></a>**ruby-width** · *paginator* · When the text above is wider than the word, the word MUST be widened to it: what is lacking is shared around each letter that is Chinese or Japanese, and in other scripts stands at both sides of the word. When it is narrower, it stands in the middle. When both are Chinese or Japanese, its letters are spread over the width.

## 8. Chinese and Japanese

<a id="autospace"></a>**autospace** · *paginator* · `text-autospace: ideograph-alpha` MUST add an eighth of the size of the Chinese or Japanese letter between it and a letter of another script, `ideograph-numeric` between it and a digit, and `normal` both. There is no such space at the edge of a line, or beside a space or punctuation. When nothing is written it is `no-autospace`, and not `normal` as in CSS.

## 9. Hebrew numbers

<a id="numbers-clean"></a>**numbers-clean** · *paginator* · With `--pagehtml-hebrew-numbers: clean` on `:root`, these numbers MUST be written in the order at the right, wherever the paginator writes a number in `hebrew`, also after thousands. No other number changes:

| Number | `none` | `clean` |
|---|---|---|
| 270 | רע | ער |
| 272 | רעב | ערב |
| 275 | רעה | ערה |
| 298 | רצח | רחצ |
| 304 | שד | דש |
| 344 | שמד | שדמ |
| 698 | תרצח | תרחצ |
| 744 | תשמד | תשדמ |

<a id="numbers-clean-text"></a>**numbers-clean-text** · *reader, paginator* · A number that is written in the text, such as the sign of a note, stays as it is written.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (1): [ruby-write](#ruby-write)

**Reader** (3): [form-text](#form-text), [ruby-read](#ruby-read), [numbers-clean-text](#numbers-clean-text)

**Paginator** (34): [lines-greedy](#lines-greedy), [lines-optimal](#lines-optimal), [space-min](#space-min), [last-line](#last-line), [last-line-limits](#last-line-limits), [word-break-all](#word-break-all), [word-wide](#word-wide), [fill-order](#fill-order), [fill-letters](#fill-letters), [fill-limit](#fill-limit), [fill-kashida](#fill-kashida), [fill-kashida-place](#fill-kashida-place), [fill-last](#fill-last), [hyphen-none](#hyphen-none), [hyphen-auto](#hyphen-auto), [hyphen-limits](#hyphen-limits), [hang-what](#hang-what), [hang-width](#hang-width), [hang-not](#hang-not), [hang-allow](#hang-allow), [step-line](#step-line), [grid-place](#grid-place), [grid-snap](#grid-snap), [grid-not](#grid-not), [form-caps](#form-caps), [form-width](#form-width), [form-features](#form-features), [deco-line](#deco-line), [emphasis-marks](#emphasis-marks), [ruby-draw](#ruby-draw), [ruby-width](#ruby-width), [autospace](#autospace), [numbers-clean](#numbers-clean), [numbers-clean-text](#numbers-clean-text)

**Editor** (1): [form-text](#form-text)
<!-- /generated -->
