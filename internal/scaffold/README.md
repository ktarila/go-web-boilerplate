# scaffold

*In Symfony: MakerBundle.*

This package changes the source code of the project, for `make init` and `make feature`. The result is ordinary code,
which does not use this package.

| | |
|---|---|
| `stage.go` | `Stage`, a copy of the project in which a change is prepared |
| `generate.go` | runs sqlc, the OpenAPI generator, the formatters, and the compilers in the copy |
| `apply.go` | shows the differences, and writes them to the project |

A change is made in the copy first. It can therefore be compiled and shown before a file of the project is written:

```go
stage, err := scaffold.NewStage(".")
defer stage.Close()

err = stage.Edit(scaffold.Edit{File: "README.md", Old: "Shop", New: "Store"})
changes, err := stage.Changes()
err = stage.Diff(os.Stdout, changes, false)
err = stage.Apply(changes)
```

- `Edit` replaces text that occurs exactly once in the file, and otherwise returns an error.
- `Create` does not replace a file.
- `Apply` does nothing if the project has changed since it was copied. If a file cannot be written, the files that were
  already written are restored.

No database is opened, and `.env` is not read or changed.
