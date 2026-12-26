---
title: "Every kind of *thing*"
subtitle: What the writer knows
author: [First Author, Second Author]
date: 2026-12-26
lang: en
papersize: a5
margin: 15mm 18mm
abstract: |
  A short summary with a note.^[Of the abstract.]
---

# First chapter {#first}

Plain, *italic*, **bold**, ***both***, ~~struck~~, [under]{.underline}, H~2~O, x^2^, [small]{.smallcaps}, "quoted 'inside' it", `code  with   spaces` & an escaped < sign.
A hard\
break, [marked]{.mark}, [עברית]{lang=he}, and soft\ hyphens co­operate.

See [the tables](#tables), page [](#tables){.pageref}, [a site](https://example.org/?a=1&b=2), [a script](javascript:go()), [a lost place](#nowhere), [](#nowhere){.pageref}.

A note.[^1] Another^[Inline, with a [link](https://example.org).] and [one in a link^[Called from a link.]](https://example.org).

[^1]: First paragraph of the note.

    Second paragraph.

        code in a note

## Lists

- tight
- two^[A note of an item.]
    1. inner
    2. inner

3) from three

4) loose

   with two paragraphs

a. letters
b. letters

- [ ] to do
- [x] done

Term
:   Its meaning.^[A note of a meaning.]

Other
:   One.
:   Two.

| A line of verse
|    and one set in

> A quotation.
>
> - with a list

```python
def f(x):
    if x:

        return "<b>"  # two  spaces
```

* * *

\newpage

## Tables {#tables}

| Left | Right | Centre |
|:-----|------:|:------:|
| a    |     1 |   x    |
| b^[A note of a cell.] | 2 | y |

: A caption^[A note of a caption.]

+-----------+-----------+
| Wide      | Cells     |
+===========+===========+
| two rows  | - a list  |
|           | - in it   |
|           +-----------+
|           | below     |
+-----------+-----------+

![A figure with *words*^[A note of a figure.]](plan.png){#fig width=50%}

An image ![inline](plan.png){height=20} in a line, one that is ![not there](none.png), and one of ![another kind](sign.svg).

::: {.warning lang=he}
פסקה בעברית.
:::

Raw: a<br>b <kbd>K</kbd> <!-- nothing -->

<div onclick="go()">A box</div>

Math: $x^2 + \alpha$ and

$$\frac{a}{b}$$

###### Deepest

####### Not a heading
