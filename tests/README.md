# The test suite

A folder for every rule, named by the rule: those of [the core](../en/core.md) in [core/](core/), and those of each of [the modules](../en/core.md#24-modules) in a folder of its name beside it, such as `layout/`. There is no code in it, so a program in any language can be held against it. Its licence is [BSD 3-Clause](../LICENSE.md#bsd-3-clause).

## What is in a folder

`test.json` names the rule, the roles it binds, its level, and a list of tests. The other files are what the tests speak of. `why`, where there is one, is for people.

| `kind` | What is there | What passes |
|---|---|---|
| `check` | `valid`, `invalid`: two files. `finding`: the rule, the level, and the line and column where it is broken | A checker finds nothing against this rule and no error in the valid file, and finds this in the invalid one. With `sealed`, the files are made for others to receive. With `whole`, they are held to be PageHTML files. Without it they are [content](../en/core.md#12-content-and-file), and what **renderer-required** asks for is not looked for |
| `report` | `file`, `right`, `wrong`: lists of findings | A checker gives the list in `right`, in this order |
| `read` | `file`, `right`, `wrong`: what a reader gives | The result has all that `right` says, and not all that `wrong` says |
| `pages` | `file`, `right`, `wrong`: what a paginator gives | The same |
| `save` | `file`, `edit`, `right`, `wrong`: a file, what is done in it, and files | The saved file is the same document as `right`, by the rule **save-same** |
| `person` | `question`, `right`, `wrong` | A person answers |

**Why a wrong result, and not a wrong file.** A rule for writers is broken by a file. A rule for programs is broken by a program, on a file that is good. So its test has a result that keeps the rule, and one that breaks it and that a test must refuse.

## How a result is compared

- Only what is named counts. A list has to be as long as the one in the test.
- `false` also stands for something that is not there.
- Lengths are in px and may differ by 0.1.
- `rightIsOneOf`, in place of `right`, is a list of results that the rule allows. One of them is enough.
- In a file of `save`, `data-pagehtml-block="*"` stands for any value that is allowed. Values that were added are no difference. `"right": null` says that the file may not be written over.

## What a paginator gives

`reported`: whether it said that something in the file is not as it should be. `sealed`: whether it takes the file to be sealed. `pages`: a list, where each page has

| Name | What it is |
|---|---|
| `side`, `width`, `height`, `background` | The side of the page, its sheet and its color |
| `lines` | From the top down, and from left to right where the tops are the same, notes included. `text` without the space at its end and without soft hyphens. `x` and `width` of what is drawn, `y` and `height` of the line box, `baseline`. `note`: it is of a note. `hyphen`: a hyphen is drawn at its end. `marker`: the `text`, `x` and `width` of the marker of a list, without its space. `words`: what is between the spaces, in the order of the text, and `slanted` where it is. `turned`: by how many degrees the line is turned clockwise, and then its box is the one it takes on the sheet. `cut`: only a part of its height is seen. A line that holds only what floats is not told |
| `boxes` | The margin boxes that are drawn: `name`, `text`, and where the text starts. A running element has one for each of its lines. The number of a line has the name `line-number`, and words on the line above the notes `footnote` |
| `images`, `cells` | Where each image is, and each cell of a table with its borders |
| `frames` | Blocks with a border or a background |
| `noteLine` | The line above the notes, as the core has it |
| `noteLines` | The parts of that line that are drawn |
| `placed` | What stands at a place on the page, the lowest first, each with its border and before any `rotate`. `behind`: it is behind the text |
| `columnLines` | The lines between columns |
| `border` | The border of the page: the box of its outer sides, and `sides`, those that are drawn |

All places are from the top left corner of the sheet.

## What a reader gives

`reported` as above. `edition`: a number, or null when it is not known. `text`: the paragraphs that are not hidden, in order, without the notes. `names`: the `data-pagehtml-block` of each of them, or null. `hidden`: the hidden text. `notes`: the `id`, the `text` and the `call` of each, with an end of a line between the paragraphs of one note. `links`: the `text` of each and what it `opens`, or null when it is only text.

## The edits of `save`

`find` is text that is in the file once. `insert` puts text after it. `"do": "split"` splits the paragraph there, and `"do": "join"` joins the paragraph with the next. `"do": "pages"` changes nothing, and saves after the pages were computed. `"do": "accept"` takes every change that is tracked in the file, and `"do": "reject"` refuses every one. `"do": "open"` opens the file on the day of `on`, and saves it.

## The fonts

The files carry fonts made for the suite. A letter is a square as wide as the size of the font, or half of it, so every result can be worked out by hand: on most sheets a page is 8 lines of 16 letters.

## Changing it

The folder is made from `cases.ts` by `suite.ts`. A result comes from the text of the standard, and not from what a program gave.
