# An example: a reader and a writer in Go

A small program that reads the text of a PageHTML file and writes valid files, for [the core](../en/core.md) of edition 1. It is here to be read and copied from. **It is an example and not a library:** its interface may change, and nobody promises to maintain it.

It was written by an AI agent (Claude) that had the text of the standard and nothing of any other program. Two faults that the test suite found in its reader were mended afterwards.

## To run

It needs Go 1.27.

```sh
go build -o example .
./example read ../tests/core/note-reader/file.html
./example write tasks/2-article.json article.page.html
go test .
```

`read` prints what is in the file as JSON, in the form that [the test suite](../tests/README.md#what-a-reader-gives) asks for, and says on the error output what is not as it should be. `write` makes a file with its fonts inside, out of a description of a document. The form of the description is of this example, and not of the standard.

## Where to look

| File | What is in it |
|---|---|
| `doc.go` | Opening a file: the edition, the renderer part, the names, the styles and the cascade |
| `read.go` | From the tree to paragraphs, hidden text, notes and links |
| `css.go`, `values.go` | The part of CSS that the core allows |
| `tables.go` | The elements, attributes and properties, made from the tables of the core by `gentables.py` |
| `check.go` | Rules that a reader can report |
| `write.go`, `font.go` | Writing a file, and which font may be put in it |
| `suite_test.go` | How the test suite is run: about 80 lines |

## What it does not do

- It makes no pages and edits no files.
- It knows the core only. What belongs to a module it reads as something it does not know: the text is shown and reported.
- It cannot open WOFF 2 fonts for writing.

## Licence

Apache License 2.0, in [LICENSE](LICENSE). The fonts in `fonts/` are under the SIL Open Font License, with their licences beside them. `closed.woff` was made for this example: it is there to be refused.
