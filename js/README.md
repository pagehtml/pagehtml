# The JavaScript of PageHTML

The source of two packages. They work in Node and in a browser.

| Folder | What is in it |
|---|---|
| [open/](open/README.md) | `@pagehtml/document`: opens, changes, writes and checks a file |
| [check/](check/README.md) | `@pagehtml/check`: the checker alone, as a command and as a function |
| `document/` | What both are made of: reading a file, its model, changing it, and writing it back |
| `fonts/` | Reading a font file: what it covers, and whether it may be embedded |
| `test/` | Runs the [test suite](../tests/README.md) of the standard on the built package, and the examples of its README |

It lays out no pages. [The renderer](https://github.com/pagehtml/renderer) does, and [the guide](../en/build.md) says how to write another.

```sh
npm ci
npm test
```

This builds both packages into `open/dist` and `check/dist`, checks the types, and runs the tests. What is on npm is built the same way.

The code in `document/` is also used by an editor, so there is more in it than the two packages call. To learn how a reader works, [the example in Go](../example/README.md) is much shorter.

## Licence

[Apache License 2.0](open/LICENSE). The notices of `parse5`, `entities` and `fflate`, which go into the built files, are written into them by the build.
