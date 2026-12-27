# PageHTML 1: Review

**Module `review` of edition 1, draft for comments, 27 December 2026.** Not frozen: until it is, any rule may change. This English text is the one that decides.

## Abstract

This module lets several people work on one text and see what each of them did. It keeps changes in the file until someone takes or refuses them: text put in, taken out or moved, a new look, rows and cells of a table. It also keeps comments, with the text each one is about and the answers to it.

The module adds to [the core](../core.md), whose words, roles and rules hold here too. To take a change is to agree to it, and to refuse it is to go back to what was before.

## Contents

<!-- generated: contents -->
- [1. What the module adds](#1-what-the-module-adds)
- [2. Changes in the text](#2-changes-in-the-text)
- [3. The end of a paragraph](#3-the-end-of-a-paragraph)
- [4. Changes of the look](#4-changes-of-the-look)
- [5. Rows and cells](#5-rows-and-cells)
- [6. Comments](#6-comments)
- [7. A document that asks for tracking](#7-a-document-that-asks-for-tracking)
- [8. When a file is saved](#8-when-a-file-is-saved)
- [Appendix. Rules by role](#appendix-rules-by-role)
<!-- /generated -->

## 1. What the module adds

### 1.1 Elements

<!-- generated: elements -->
`ins`, `del`
<!-- /generated -->

### 1.2 Attributes

<!-- generated: attributes -->
| Attribute | On | Values |
|---|---|---|
| `datetime` | `ins` `del` `time` |  |
| `hidden` | `section` |  |
| `aria-details` | `span` |  |
| `data-pagehtml-review` | `section` |  |
| `data-pagehtml-author` | `div` `ins` `del` |  |
| `data-pagehtml-time` | `div` |  |
| `data-pagehtml-comment-done` | `div` | `true \| false` |
| `data-pagehtml-move` | `ins` `del` |  |
| `data-pagehtml-end` | blocks |  |
| `data-pagehtml-end-author` | blocks |  |
| `data-pagehtml-end-time` | blocks |  |
| `data-pagehtml-change` | `tr` `td` `th` |  |
| `data-pagehtml-change-author` | `tr` `td` `th` |  |
| `data-pagehtml-change-time` | `tr` `td` `th` |  |
| `data-pagehtml-was` | blocks, runs, `table`, `col` |  |
| `data-pagehtml-was-class` | blocks, runs, `table`, `col` |  |
| `data-pagehtml-was-lang` | blocks, runs, `table`, `col` |  |
| `data-pagehtml-was-dir` | blocks, runs, `table`, `col` |  |
| `data-pagehtml-was-tag` | blocks, runs, `table`, `col` |  |
<!-- /generated -->

It also adds the role `comment` on a `div`, and the `meta` name `pagehtml-track`.

### 1.3 Without the module

A program without this module shows the text with its changes in it, what was taken out beside what was put in, and in its look of today. It shows no comments, because they are in a hidden section. Nothing is lost when it saves the file, by the rules of the core for what is not understood.

## 2. Changes in the text

```html valid-body
<p>We meet on <del datetime="2026-12-23T09:00:00Z" data-pagehtml-author="Dana">Tuesday</del><ins
  datetime="2026-12-23T09:00:00Z" data-pagehtml-author="Dana">Wednesday</ins>.</p>
```

<a id="change-write"></a>**change-write** · *writer* · Text that was put in stands in `ins`, and text that was taken out stands in `del`. They MUST stand inside a line, and MUST NOT stand around paragraphs, lists, tables, rows or cells. Text that was put in and then taken out is `<ins><del>…</del></ins>`. A `br` can stand in either.

<a id="change-who"></a>**change-who** · *writer* · `data-pagehtml-author` is the name of whoever made the change, and `datetime` is when. Both may be missing. A `datetime`, like a `data-pagehtml-time`, MUST be a day or a day and a time as HTML writes them, such as `2026-12-23T09:00:00Z`.

<a id="change-draw"></a>**change-draw** · *reader, paginator* · Both `ins` and `del` are text of the document: they are measured and take their place. `ins` MUST be drawn with a line under it and `del` with a line through it, besides the lines the text itself has. A `text-decoration` that the file gives to these elements has no effect.

<a id="change-settle"></a>**change-settle** · *editor* · To take a change, the `ins` MUST become plain text, and the `del` MUST go with all that is in it. To refuse it, the other way round.

<a id="change-space"></a>**change-space** · *reader, paginator* · Two spaces beside each other are one, also when one of them is in a change and the other is not, and then it MUST count as the one outside, so that words stay apart when the change is refused. A space in an `ins` beside a space in a `del` stays, and both are shown.

<a id="move-write"></a>**move-write** · *writer* · Text that was moved is a `del` where it was and an `ins` where it is now, with one name in `data-pagehtml-move` on both. The attribute MUST NOT stand on any other element.

<a id="move-settle"></a>**move-settle** · *editor* · The two sides of a move MUST be taken or refused together. A side that is alone in the file is a plain change.

## 3. The end of a paragraph

<a id="end-write"></a>**end-write** · *writer* · When a paragraph was divided or joined to the next, the change is of its end. It MUST be written on the element of the paragraph before the end: `data-pagehtml-end` is `ins` or `del`, and `data-pagehtml-end-author` and `data-pagehtml-end-time` say who and when. These two MUST NOT stand without it.

<a id="end-settle"></a>**end-settle** · *editor* · To take an end that is `del`, or to refuse one that is `ins`, MUST join the paragraph with the next one. What stays is the element of the first. The `data-pagehtml-block` that stays is that of the first when an end that was there goes, as in any joining, and that of the last when an end that was put in goes. For that, an editor that writes a new end as a change MUST leave the value on the part after it, and give the part before it another.

<a id="end-alone"></a>**end-alone** · *editor* · When no paragraph follows in the same text, because a table does, or the cell or the body ends, the change is of the whole paragraph. The paragraph MUST then go with all its text.

<a id="end-space"></a>**end-space** · *reader, paginator* · A space before an end that has `data-pagehtml-end`, or after it, MUST NOT be shown. It counts again when the two paragraphs are joined.

## 4. Changes of the look

<a id="look-write"></a>**look-write** · *writer* · A change of the look is written on what was changed: the element of a paragraph, a table, a column, a row or a cell, or a `span` around the text. The look of today is written as always. `data-pagehtml-was` MUST hold declarations of CSS, only of the properties that changed, with the value each had, and `unset` for one that was not declared. `data-pagehtml-was-class`, `-lang`, `-dir` and `-tag` hold the classes, the language, the direction and the element that were, and are empty where there was none. `data-pagehtml-author` and `data-pagehtml-time` say who and when, and stand beside one of these.

```html valid-body
<p style="text-align: center" data-pagehtml-was="text-align: unset"
  data-pagehtml-author="Dana" data-pagehtml-time="2026-12-23T09:05:00Z">To all members</p>
```

<a id="look-draw"></a>**look-draw** · *paginator* · These attributes MUST NOT change what is on the page.

<a id="look-settle"></a>**look-settle** · *editor* · To take a change of the look, its attributes MUST go. To refuse it, each declaration in `data-pagehtml-was` MUST take the place of the one of today, `unset` MUST take it away, and the classes, the language, the direction and the element MUST be what they were.

<a id="look-once"></a>**look-once** · *editor* · A text or a paragraph has one change of the look. When it is changed again, what is kept MUST be the look before the first change, under the name of the last to change it. When the first look comes back, nothing is changed any more.

## 5. Rows and cells

<a id="cell-write"></a>**cell-write** · *writer* · A row or a cell that was put in or taken out has `data-pagehtml-change`, which MUST be `ins` or `del`, on its `tr`, `td` or `th`, with `data-pagehtml-change-author` and `data-pagehtml-change-time`. These two MUST NOT stand without it. A column is its cells, and a whole table is all its rows.

<a id="cell-draw"></a>**cell-draw** · *paginator* · Such rows and cells MUST be drawn in their place, and the text in them with the line of `ins` or of `del`.

<a id="cell-settle"></a>**cell-settle** · *editor* · To take a `del` or to refuse an `ins`, the row or the cell MUST go with all that is in it. A column whose cells all go is one column less, and a table with no rows goes too. Otherwise the attributes go.

## 6. Comments

```html valid-body
<p>We meet <span aria-details="c1">in the morning</span>.</p>
<section hidden data-pagehtml-review>
<div role="comment" id="c1" data-pagehtml-author="Ron" data-pagehtml-time="2026-12-23T10:00:00Z"><p>At what time?</p>
<div role="comment" data-pagehtml-author="Dana"><p>At nine.</p></div></div>
</section>
```

<a id="comments-place"></a>**comments-place** · *writer* · All the comments MUST stand in one `<section hidden data-pagehtml-review>` at the end of the body, with nothing else in it. Only [the renderer part](../core.md#33-the-renderer-part) can come after it. Each comment is a `<div role="comment">` in it. The answers to a comment are such elements inside it, after its text, and have no answers of their own.

<a id="comment-write"></a>**comment-write** · *writer* · A comment MUST have an `id`, and an answer needs none. In a comment there MUST be only `p`, `ul`, `ol`, `li`, `br`, `b`, `strong`, `i`, `em`, `u` and `a`. `data-pagehtml-comment-done="true"` says that it was dealt with.

<a id="comment-point"></a>**comment-point** · *writer* · The text a comment is about stands in a `span` whose `aria-details` is the `id` of the comment, or several with a space between them. A comment on several paragraphs has several such elements. A comment on a place with no text has an empty one. Each `id` that is named there MUST be of a comment, and each comment MUST be named at least once.

<a id="comment-draw"></a>**comment-draw** · *reader, paginator* · Comments MUST NOT be on the page and MUST NOT take a place on it, and are no part of the text of the document. What is in a comment and is not in the list of **comment-write** is read as text alone.

## 7. A document that asks for tracking

<a id="track-write"></a>**track-write** · *writer* · `<meta name="pagehtml-track">` asks for changes to be tracked. Its `content` MUST be `on` or `off`. A file without it is as one with `off`.

<a id="track-on"></a>**track-on** · *editor* · An editor that opens a file with `on` MUST write each edit as a change, and MUST tell whoever opened it. An editor that cannot do so MUST tell them that too. The line protects nothing.

## 8. When a file is saved

<a id="review-keep"></a>**review-keep** · *editor* · An editor that does not take or refuse a change MUST write it back: who, when, on what it is, the former look, the two sides of a move, and each comment with its answers in their order and the text it is about.

## Appendix. Rules by role

<!-- generated: rules -->
**Writer** (10): [change-write](#change-write), [change-who](#change-who), [move-write](#move-write), [end-write](#end-write), [look-write](#look-write), [cell-write](#cell-write), [comments-place](#comments-place), [comment-write](#comment-write), [comment-point](#comment-point), [track-write](#track-write)

**Reader** (4): [change-draw](#change-draw), [change-space](#change-space), [end-space](#end-space), [comment-draw](#comment-draw)

**Paginator** (6): [change-draw](#change-draw), [change-space](#change-space), [end-space](#end-space), [look-draw](#look-draw), [cell-draw](#cell-draw), [comment-draw](#comment-draw)

**Editor** (9): [change-settle](#change-settle), [move-settle](#move-settle), [end-settle](#end-settle), [end-alone](#end-alone), [look-settle](#look-settle), [look-once](#look-once), [cell-settle](#cell-settle), [track-on](#track-on), [review-keep](#review-keep)
<!-- /generated -->
