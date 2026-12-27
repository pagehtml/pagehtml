# PageHTML 1: Scholarly

**Module `scholarly` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module is for books that are studied: a text with several kinds of notes, commentaries that surround it as on a page of the Talmud, references in the margin, opening words, wide letters, a word at the foot of the page that says how the next one begins, pages counted by leaves, and an index in the order of the books.

The module adds to [the core](../core.md), whose words, roles and rules hold here too, and to the notes and the text beside a box of [the module `layout`](layout.md). It is experimental: it was written from printed books in Hebrew and Aramaic, and names in it may still change more than in the other modules.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Several kinds of notes](#2-several-kinds-of-notes)
- [3. Commentaries around the text](#3-commentaries-around-the-text)
- [4. Notes in the margin](#4-notes-in-the-margin)
- [5. Opening words](#5-opening-words)
- [6. Wide letters](#6-wide-letters)
- [7. The next page, and leaves](#7-the-next-page-and-leaves)
- [8. An index by the order of the books](#8-an-index-by-the-order-of-the-books)
- [Appendix A. The order of the books](#appendix-a-the-order-of-the-books)
- [Appendix B. Rules by role](#appendix-b-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Properties of its own

<!-- generated: own -->
| Property | Values | Initial | Inherited | On |
|---|---|---|---|---|
| `--pagehtml-index-order` | `letters \| books` | `letters` | no | the rule of the style Index 1 |
| `--pagehtml-wide-letters` | `none \| auto` | `none` | yes | justified lines |
| `--pagehtml-opening-word` | `none \| <opening-word>` | `none` | no | paragraphs |
| `--pagehtml-opening-align` | `none \| top` | `none` | no | a div that floats |
| `--pagehtml-note-area` | `<area-name>` | `footnote` | no | a footnote |
| `--pagehtml-note-areas` | `none \| <note-areas>` | `none` | no | @page |
<!-- /generated -->

It also adds `@footnote` with the name of an area inside `@page`, the counter style `pagehtml-daf`, and `pagehtml-first-word(next-page)` in the `content` of a margin box.

### 1.2 Kinds of values

<!-- generated: types -->
| Type | What it is |
|---|---|
| `<opening-word>` | `<integer [2,99]> <length [0,∞]>?` |
| `<area-name>` | `footnote, or a name of an area` |
| `<note-areas>` | `names: a comma between rows, a space between two in one row; around() and margin()` |
<!-- /generated -->

### 1.3 Without the module

A program without this module shows all the text. Its notes are in one area at the foot of the page, or after the block that calls them. The opening words are in their own look, and pages have plain numbers.

## 2. Several kinds of notes

```html valid
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="pagehtml" content="1">
<title>Two kinds of notes</title>
<style>
body { line-height: 1.5; font-kerning: none; }
@page { --pagehtml-note-areas: meaning, sources; }
aside.m { --pagehtml-note-area: meaning; }
aside.s { --pagehtml-note-area: sources; }
</style>
</head>
<body>
<p>In the beginning<a href="#m1" role="doc-noteref">1</a> was a word<a href="#s1" role="doc-noteref">a</a>.</p>
<aside class="m" role="doc-footnote" id="m1"><p>1 At first.</p></aside>
<aside class="s" role="doc-footnote" id="s1"><p>a The first chapter.</p></aside>
</body>
</html>
```

<a id="areas-write"></a>**areas-write** · *writer* · `--pagehtml-note-areas` in `@page` names the areas of notes. A comma MUST stand between two rows of areas, and a space between two areas in one row, of which there are no more than four. A name begins with a letter or `_`, has letters, digits, `-` and `_` after it, in any script, and is there once. `around()` holds one or two names and MUST be first. `margin()` holds one. Neither of them holds `footnote`.

<a id="areas-belong"></a>**areas-belong** · *paginator* · A note MUST stand in the area that its `--pagehtml-note-area` names. A name that the page does not mention, or none, is the area `footnote`, which is the last at the foot of the page when it is not written. Small and capital letters are the same in a name.

<a id="areas-rows"></a>**areas-rows** · *paginator* · The rows of areas MUST stand one under another at the foot of the page, in the order they are written, each with its own line above it. Areas in one row MUST be equally wide, with the `column-gap` of `@footnote` between them, or its font size when it is not written. The first is on the side where lines start.

<a id="areas-empty"></a>**areas-empty** · *paginator* · An area with no notes on a page MUST NOT take any height, and has no line. An area beside it in the row stays as wide as it was.

<a id="areas-start"></a>**areas-start** · *paginator* · In every area, a note MUST begin on the page of its call, by the rules of the core. What does not fit goes on in the same area of the next page, before the notes that are called there.

<a id="areas-own"></a>**areas-own** · *paginator* · `@footnote name` MUST describe the area of that name, with the properties that `@footnote` has. What it does not say is as `@footnote` says.

<a id="areas-numbers"></a>**areas-numbers** · *writer, paginator* · The numbers are written in the file, and each area has a series of its own. With `counter-reset: footnote` in `@page` each of the series MUST start again on every page.

## 3. Commentaries around the text

`--pagehtml-note-areas: around(rashi tosafot)` sets one or two areas around the text, and other areas can follow them at the foot of the page.

<a id="around-sides"></a>**around-sides** · *paginator* · The first area MUST stand at the inner side of the page and the second at the outer. Beside the text, an area is as wide as the `width` of its `@footnote`, or 29% of the text area less the two gaps when none is written. The gap is the `column-gap` of `@footnote`.

<a id="around-top"></a>**around-top** · *paginator* · The first four lines of the commentaries MUST stand above the text, each commentary in half of the width, less half of the gap, and one that is alone in all of it. When both have fewer lines, the text starts under those there are. Four lines are four times the height of the first line of the first commentary. The text begins half of a gap lower. From there the commentaries go down at its sides.

<a id="around-close"></a>**around-close** · *paginator* · Where a commentary ends, the text MUST take its room. Half of a gap under the end of the text, the commentaries MUST widen to half of the width again, and one that is left alone takes the whole width.

<a id="around-heading"></a>**around-heading** · *paginator* · A heading that opens the page MUST stand above all of it, over the whole width. These areas have no line and no words above them.

<a id="around-start"></a>**around-start** · *paginator* · Each commentary MUST begin on the page of its call, and for that the text ends earlier on the page where it has to. Only when the commentaries on one line fit together on no page can one of them begin on the next. What is left of a long one goes on at the top of the next page.

<a id="around-lines"></a>**around-lines** · *paginator* · Paragraphs that can stand beside a commentary MUST be broken line by line, as beside an image, on every page. Each commentary starts a line, whatever its `footnote-display`.

<a id="around-not"></a>**around-not** · *paginator* · On a page with a table, an image that text flows beside, columns or a tab, the areas MUST stand at the foot of the page, side by side.

## 4. Notes in the margin

`--pagehtml-note-areas: margin(sources)` sets the notes of an area beside the lines that call them.

<a id="margin-room"></a>**margin-room** · *writer* · The margin of the page MUST be at least as wide as the notes and their distance from the text together.

<a id="margin-place"></a>**margin-place** · *paginator* · The first baseline of such a note MUST be at the height of the baseline of the line that calls it. The side is `outer`, `inner`, `left` or `right` after the name, as in `margin(sources inner)`, and `outer` when none is written. The `width` of the `@footnote` of the area is how wide it is, 18mm when not written, and `column-gap` is the distance from the text, 3mm when not written.

<a id="margin-close"></a>**margin-close** · *paginator* · A note that would stand on the one before it MUST go down to the end of that one. Notes that pass the foot of the text area MUST go up, with those above them. What still has no room goes on at the top of the margin of the next page.

<a id="margin-free"></a>**margin-free** · *paginator* · Such an area MUST NOT take room from the text, and has no line and no words above it. A note from a table that is turned stands with the plain notes.

## 5. Opening words

<a id="opening-word"></a>**opening-word** · *paginator* · With `--pagehtml-opening-word: 2` the second line of the paragraph MUST start after the width of its first word. With `3` the third does too, and so on. The lines after them start where they always do.

<a id="opening-width"></a>**opening-width** · *paginator* · The first word is the text up to the first space, of any kind, or `br`, and its look is that of the text. A sign of a note that touches it MUST NOT be counted. The distance after it is the length that is written after the number, or the width of a space in the font of the paragraph. The indent of the first line is added.

<a id="opening-whole"></a>**opening-whole** · *paginator* · The paragraph MUST be broken as one with these widths. A page or a column MUST NOT end before the last of these lines.

<a id="opening-not"></a>**opening-not** · *paginator* · The property has no effect when the word and the distance take more than half of the line, nor in a paragraph with a tab.

<a id="opening-align"></a>**opening-align** · *paginator* · With `--pagehtml-opening-align: top`, a `div` that floats MUST be moved up or down until the tops of the letters of its first line are at the height of those of the first line beside it. The top is that of the letter he (U+05D4), or of H when the first letter is not Hebrew, each in its own font and size. The box moves with its frame, and the lines beside it stay. There is no effect in a cell, nor when the first line does not fit beside the box.

## 6. Wide letters

<a id="wide-when"></a>**wide-when** · *paginator* · With `--pagehtml-wide-letters: auto`, lines MUST be broken as without it. Only in a justified line whose spaces come out wider than 1.5 times their own width are letters drawn wide. A last line, and a line with a tab, have none.

<a id="wide-which"></a>**wide-which** · *paginator* · The letters are alef, dalet, he, kaf, lamed, final mem, resh and tav, in the wide forms that the font has for them, in this order, from U+FB21 to U+FB28. They MUST be taken from the end of the line back, no more than one in a word and the last that can be, until the spaces are down to that limit. A letter with a point or an accent is not one of them, nor is one whose wide form is no wider.

<a id="wide-text"></a>**wide-text** · *paginator* · In the text, for finding and for copying, the letter MUST stay the plain one.

<a id="wide-order"></a>**wide-order** · *paginator* · With `text-justify: inter-character` no letter is drawn wide. Where `--pagehtml-word-space-max` is written too, wide letters come before it.

## 7. The next page, and leaves

<a id="next-word"></a>**next-word** · *paginator* · `pagehtml-first-word(next-page)` MUST be the first word of the text of the next page, as it is there, with its points. A word is what stands between two spaces, without the punctuation around it, but with a geresh at its end. The sign of a note, an image and a head of a table that is repeated are not words.

<a id="next-none"></a>**next-none** · *paginator* · On the last page, and before a page that is empty or has only notes, there MUST be no word. The word never changes where pages end.

<a id="leaf-number"></a>**leaf-number** · *paginator* · In the counter style `pagehtml-daf` every two numbers are the two sides of one leaf. The number *n* MUST be written as the half of *n*, rounded up, in the counter style `hebrew`, a no-break space (U+00A0), and `ע״א` when *n* is odd or `ע״ב` when it is even. From 1 to 21998 it is so, and any other number is written in `decimal`.

| Number | As it is written |
|---|---|
| 1 | `א ע״א` |
| 2 | `א ע״ב` |
| 3 | `ב ע״א` |
| 30 | `טו ע״ב` |

## 8. An index by the order of the books

<a id="index-order"></a>**index-order** · *writer, editor* · `--pagehtml-index-order: books`, in the rule of the style that is named `Index 1`, says that the indexes of the file are sorted by the books they name, and not by the letters. It is not in any other rule. An editor that makes an index MUST then sort the entries by group, by book, and by the numbers after the name. The groups are the Bible, the Mishnah, the Babylonian Talmud, the Jerusalem Talmud and the Tosefta, in this order, and the books of each are in [Appendix A](#appendix-a-the-order-of-the-books). Entries that name no such place come after all the others, by their letters.

<a id="index-place"></a>**index-place** · *editor* · An entry is a place when it begins with a name of a book, and has only numbers after it, in letters or in digits. The numbers can be entries under the name, as in `שמות:ג, ב`. A tractate with `משנה`, `ירושלמי` or `תוספתא` before it is of that group. With nothing before it, it MUST be of the Babylonian Talmud when Appendix A says that the tractate is in it, and otherwise of the Mishnah. After a leaf, `ע״א` or a full stop is its first side, and `ע״ב` or a colon its second.

## Appendix A. The order of the books

### A.1 The Bible

| Place | Book |
|---|---|
| 1 | בראשית |
| 2 | שמות |
| 3 | ויקרא |
| 4 | במדבר |
| 5 | דברים |
| 6 | יהושע |
| 7 | שופטים |
| 8 | שמואל א |
| 9 | שמואל ב |
| 10 | מלכים א |
| 11 | מלכים ב |
| 12 | ישעיהו |
| 13 | ירמיהו |
| 14 | יחזקאל |
| 15 | הושע |
| 16 | יואל |
| 17 | עמוס |
| 18 | עובדיה |
| 19 | יונה |
| 20 | מיכה |
| 21 | נחום |
| 22 | חבקוק |
| 23 | צפניה |
| 24 | חגי |
| 25 | זכריה |
| 26 | מלאכי |
| 27 | תהלים |
| 28 | משלי |
| 29 | איוב |
| 30 | שיר השירים |
| 31 | רות |
| 32 | איכה |
| 33 | קהלת |
| 34 | אסתר |
| 35 | דניאל |
| 36 | עזרא |
| 37 | נחמיה |
| 38 | דברי הימים א |
| 39 | דברי הימים ב |

### A.2 The tractates

They are in the order of the Mishnah, and the order is one for the four groups that have tractates. The last column says which are of the Babylonian Talmud when no group is named.

| Place | Tractate | Babylonian Talmud |
|---|---|---|
| 1 | ברכות | yes |
| 2 | פאה | no |
| 3 | דמאי | no |
| 4 | כלאים | no |
| 5 | שביעית | no |
| 6 | תרומות | no |
| 7 | מעשרות | no |
| 8 | מעשר שני | no |
| 9 | חלה | no |
| 10 | ערלה | no |
| 11 | ביכורים | no |
| 12 | שבת | yes |
| 13 | עירובין | yes |
| 14 | פסחים | yes |
| 15 | שקלים | yes |
| 16 | יומא | yes |
| 17 | סוכה | yes |
| 18 | ביצה | yes |
| 19 | ראש השנה | yes |
| 20 | תענית | yes |
| 21 | מגילה | yes |
| 22 | מועד קטן | yes |
| 23 | חגיגה | yes |
| 24 | יבמות | yes |
| 25 | כתובות | yes |
| 26 | נדרים | yes |
| 27 | נזיר | yes |
| 28 | סוטה | yes |
| 29 | גיטין | yes |
| 30 | קידושין | yes |
| 31 | בבא קמא | yes |
| 32 | בבא מציעא | yes |
| 33 | בבא בתרא | yes |
| 34 | סנהדרין | yes |
| 35 | מכות | yes |
| 36 | שבועות | yes |
| 37 | עדויות | no |
| 38 | עבודה זרה | yes |
| 39 | אבות | no |
| 40 | הוריות | yes |
| 41 | זבחים | yes |
| 42 | מנחות | yes |
| 43 | חולין | yes |
| 44 | בכורות | yes |
| 45 | ערכין | yes |
| 46 | תמורה | yes |
| 47 | כריתות | yes |
| 48 | מעילה | yes |
| 49 | תמיד | yes |
| 50 | מידות | no |
| 51 | קינים | no |
| 52 | כלים | no |
| 53 | אהלות | no |
| 54 | נגעים | no |
| 55 | פרה | no |
| 56 | טהרות | no |
| 57 | מקואות | no |
| 58 | נדה | yes |
| 59 | מכשירין | no |
| 60 | זבים | no |
| 61 | טבול יום | no |
| 62 | ידים | no |
| 63 | עוקצין | no |

## Appendix B. Rules by role

<!-- generated: rules -->
**Writer** (4): [areas-write](#areas-write), [areas-numbers](#areas-numbers), [margin-room](#margin-room), [index-order](#index-order)

**Paginator** (28): [areas-belong](#areas-belong), [areas-rows](#areas-rows), [areas-empty](#areas-empty), [areas-start](#areas-start), [areas-own](#areas-own), [areas-numbers](#areas-numbers), [around-sides](#around-sides), [around-top](#around-top), [around-close](#around-close), [around-heading](#around-heading), [around-start](#around-start), [around-lines](#around-lines), [around-not](#around-not), [margin-place](#margin-place), [margin-close](#margin-close), [margin-free](#margin-free), [opening-word](#opening-word), [opening-width](#opening-width), [opening-whole](#opening-whole), [opening-not](#opening-not), [opening-align](#opening-align), [wide-when](#wide-when), [wide-which](#wide-which), [wide-text](#wide-text), [wide-order](#wide-order), [next-word](#next-word), [next-none](#next-none), [leaf-number](#leaf-number)

**Editor** (2): [index-order](#index-order), [index-place](#index-place)
<!-- /generated -->
