# Writing a program for PageHTML

This guide is for anyone who writes a program that reads, writes, edits or lays out PageHTML files. It says where to start and in what order to continue. The rules are in [the core](core.md), and where this page and the core differ, the core decides.

## In JavaScript, start from a package

`npm install @pagehtml/document` opens a file, changes its text, writes a new one and checks it, in Node and in a browser. [Its guide](../js/open/README.md) has an example of each. To show the pages of a file, there is [the PageHTML viewer](https://pagehtml.org/renderer/): `npm install @pagehtml/renderer`. To make a PDF of it, there is [another](https://pagehtml.org/pdf/): `npm install @pagehtml/pdf`. To turn a Word file into PageHTML, or back, there is [one more](https://pagehtml.org/word/): `npm install @pagehtml/word`. The rest of this page is for whoever writes that in another language, or needs more than they do.

## Choose a role

A program does not have to do everything. Each rule of the core names the roles that it binds, and [Appendix A](core.md#appendix-a-rules-by-role) lists the rules of each role.

| You want to | Role | Rules | How much work |
|---|---|---|---|
| Export documents | Writer | 51 | Little. You need no parser, and only the elements that you use |
| Search, convert, read aloud | Reader | 22 | Little to moderate. An HTML parser, and a part of CSS |
| Change a document and save it | Editor | 20, and those of a reader and a writer for what it reads and writes | Moderate. What you do not know has to stay |
| Show or print pages | Paginator | 97 | Much. Fonts, lines, tables and footnotes |

The rules are also data, in [core-rules.json](core-rules.json): the identifier, the roles and the level of each.

**Begin with the core alone.** It is enough for letters, reports and most books. Columns, tracked changes, equations and the like are in [eight modules](core.md#24-modules), each with a text and tests of its own. Add one when your documents need it, in any order. A program without a module still shows the text of a file that uses it.

## A writer

1. Write the content in [five minutes](start.md) from your program. It is valid.
2. Put in your text. In a text write `&` as `&amp;` and `<` as `&lt;`, and in an attribute also `"` as `&quot;`.
3. Set `lang` and `dir` by the document, and give a title.
4. Add what your documents have: headings, lists, images as `data:` URLs, tables, footnotes. For each, look at [the elements](core.md#4-elements-and-attributes) and [the properties](core.md#53-properties). What is not listed there is not allowed.
5. For a file that others receive, put the fonts in it, by [the rules of fonts](core.md#8-fonts).
6. Check every kind of content that you make: `npx @pagehtml/check --content file.html`.
7. Embed a renderer, and the content is a PageHTML file ([renderer-required](core.md#renderer-required)). In JavaScript it is `embed(content)` of `@pagehtml/renderer`, and from a command line `npx @pagehtml/renderer file.html file.page.html`. In any other language, put the text of `renderer-part.html`, which is in that package, right before `</body>`. It is the same for every document. For that, the content has to carry its fonts, as WOFF or TrueType: this renderer does not read WOFF2 by itself.
8. Check the file: `npx @pagehtml/check file.page.html`.

If your documents are already in a form that Pandoc reads, [the writer for Pandoc](../pandoc/README.md) may be all that you need.

## A reader

1. **Parse with a real HTML parser** ([file-parse](core.md#file-parse)). Most languages have one. Do not read the file with regular expressions, and run no script.
2. **Find the edition** in the `meta` ([edition-all](core.md#edition-all)). With an edition that you do not know, go on reading.
3. **Leave out the renderer part** ([renderer-skip](core.md#renderer-skip)), if there is one and it is whole ([renderer-damaged](core.md#renderer-damaged)).
4. **Work out `display`** for every element ([css-cascade](core.md#css-cascade)). It is the only property that a reader has to resolve: it says what is hidden, and where a paragraph starts and ends ([element-display](core.md#element-display)).
5. **Join the spaces** ([space-collapse](core.md#space-collapse)), and take a `br` as the end of a line ([space-br](core.md#space-br)).
6. **Take the notes out of the text**, each with its call ([note-reader](core.md#note-reader)).
7. **Give the links**, and open only the addresses that are allowed ([link-open](core.md#link-open)).
8. **Meet something unknown, and go on** ([list-unknown](core.md#list-unknown)). The text in it is still text.

## An editor

Start from a reader and a writer. Then:

1. Keep what you do not know, as it was ([save-unknown](core.md#save-unknown)). It is easiest to change the tree that you parsed, and not to make the file anew.
2. After a save, the file is the same document but for what was changed ([save-same](core.md#save-same)). Save it with a renderer, the one that was there or your own. Without one, say that what was saved is content ([renderer-replace](core.md#renderer-replace)).
3. When you cannot keep something, do not write over the file ([save-refuse](core.md#save-refuse)).
4. Take care of [the lasting names of paragraphs](core.md#45-the-lasting-name-of-a-paragraph).

## A paginator

Do the reader first. Then go in this order, and run the tests of each step before the next:

1. The page and its margins, and text in one font, with lines filled from the start ([6.1 to 6.3](core.md#6-from-text-to-lines)).
2. Direction and script, if you read Hebrew or Arabic ([6.4](core.md#64-direction-and-script)). It is hard to add later.
3. The height of a line, and margins between blocks ([6.5](core.md#65-the-size-of-a-line), [6.6](core.md#66-blocks)).
4. Where a page ends ([7.2](core.md#72-where-a-page-ends)).
5. Lists, images, and margin boxes with page numbers.
6. Tables ([7.3](core.md#73-tables)), and then footnotes ([7.4](core.md#74-footnotes)). These two are most of the work.

Use a library for shaping text, such as HarfBuzz, and one for the order of letters in two directions. Your pages do not have to be the same as those of another program ([claim-pages](core.md#claim-pages)).

## Run the test suite

[The suite](../tests/README.md) has a folder for every rule, with files and with the result that is expected, as JSON. There is no code in it, so any language can use it.

1. Go over `tests/core/*/test.json`. Each has a list of `tests`. A module that you have is in a folder beside it, such as `tests/layout/`.
2. Take the tests with the `kind` of your role: `read` for a reader, `pages` for a paginator, `save` for an editor. `check` is for a checker.
3. Give your program the `file`, and turn what it gives into [the form of the suite](../tests/README.md#what-a-reader-gives).
4. Compare with `right`. [How a result is compared](../tests/README.md#how-a-result-is-compared) is three simple rules.

For a writer there is nothing to run. Check the files that it makes. The files of the suite are content, so that they stay short, but for the tests that say `whole`.

[The example in Go](../example/README.md) does this in `suite_test.go`, in about 80 lines.

## An example

[A reader and a writer in Go](../example/README.md), short enough to read in one sitting. Copy whatever helps.

## Say what your program does

Name the edition, the roles, and the modules besides the core ([claim-roles](core.md#claim-roles)): "PageHTML 1, reader, core". You need no permission and pay nothing.

Where the text of the core was not enough, please say so: that is a fault of the text.
