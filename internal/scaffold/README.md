# scaffold

*In Symfony: MakerBundle.*

This package changes the source code of the project, for `make init`, `make feature`, `make import`, `make add-gotenberg`, and `make social-logins`. The result is ordinary code,
which does not use this package.

| | |
|---|---|
| `stage.go` | `Stage`, a copy of the project in which a change is prepared |
| `generate.go` | runs sqlc, the OpenAPI generator, the formatters, and the compilers in the copy |
| `spec.go`, `ask.go` | the answers a feature is made from: read from a file, or asked for. A question with a few likely answers numbers them |
| `names.go` | what a feature is called in each place, and which names are taken |
| `feature.go` | writes a feature into the copy, from `templates/` |
| `rules.go`, `field.go` | what the templates ask about the feature and its fields |
| `import.go` | writes an [import](../filereader/README.md) into a feature |
| `gotenberg.go` | adds the Gotenberg service and `internal/pdf`, from `templates/gotenberg/` |
| `social.go` | adds `internal/social`, `internal/vault`, and their pages, from `templates/social/`, whose files are where they go in the project |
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

## Generated features

`Feature` writes a feature from a `Spec`. No rule has a default: `Spec.Check` reports each answer that is missing, and
each that no code can be generated for. The templates follow the Notices example in
[docs/new-feature.md](../../docs/new-feature.md), so both have to be changed together. Their placeholders are
`[[ ]]`, because React uses `{{ }}`.

Each file that every feature changes, such as `internal/app/app.go`, has a comment that starts with
`make feature adds`. The new line is added above it.

[`docs/feature.schema.json`](../../docs/feature.schema.json) says the same rules to an editor. It is written by hand, and
`schema_test.go` fails when a role, a type, or a limit differs from the code.

To add a type of field, add it to `Types`, to `limits` in `spec.go`, to the questions in `ask.go`, and to the methods in
`field.go`. Then use it in `testdata/products.json`, which has a field of each type. `rule` in `rules.go` is who may edit
or delete a record: the voter, the route, and the tests are all written from it.

No database is opened, and `.env` is not read or changed.
