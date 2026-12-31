# PageHTML

PageHTML is a document with pages, in one HTML file. It opens in any browser, it can go on being edited, and it can be printed. The site is [pagehtml.org](https://pagehtml.org).

**Edition 1 is a draft for comments.** Until it is frozen, any rule may change.

| Folder | What is in it |
|---|---|
| [en/core.md](en/core.md) | The core: the text that decides |
| [en/modules/](en/core.md#24-modules) | Eight modules, each with its own text: layout, typography, styles, fields, review, graphics, scholarly, print |
| [en/start.md](en/start.md) | Enough to write a document and make it a valid file, in five minutes |
| [en/build.md](en/build.md) | Writing a program: which role to choose, in what order to build it, and how to test it |
| [tests/](tests/README.md) | Files and expected results for every rule. A program in any language can be held against them |
| [example/](example/README.md) | A reader and a writer in Go, to read and copy from |
| [js/](js/README.md) | The source of the JavaScript packages: `@pagehtml/document`, that opens, changes and writes a file, and the checker |
| [pandoc/](pandoc/README.md) | A writer that makes PageHTML from all that Pandoc reads |

A program that shows the pages, `@pagehtml/renderer`, and one that makes a PDF of them, `@pagehtml/pdf`, have [a repository of their own](https://github.com/pagehtml/renderer). So has [the converter from Word and to Word](https://github.com/pagehtml/word), `@pagehtml/word`.

To check a file: `npx @pagehtml/check book.page.html`, or [in the browser](https://pagehtml.org/check/). To read or write files from JavaScript: `npm install @pagehtml/document`.

## Comments

Open an issue. The most useful one says which rule you tried to follow, by its name, and where the text was not enough. A small file that shows it helps more than a description.

The files here are made from another repository, so please suggest a change in an issue and not in a pull request.

## Licence

Anyone may implement PageHTML, also in a program that is sold. The terms for each part are in [LICENSE.md](LICENSE.md).
