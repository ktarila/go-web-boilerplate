# filereader

*In Symfony: the Serializer's `CsvEncoder` and `JsonEncoder`, and PhpSpreadsheet for reading.*

This package reads the rows of an Excel, CSV, or JSON file. The kind of file is determined from its content, not from its
name. The package does not know what the rows are for.

```go
for row, err := range filereader.Rows(file) {
	row.Number       // 14, to name the row in a message
	row.Get("Email") // the text under a heading
	row.Map()        // every value by its heading, which can be encoded as JSON
}
```

`Read` fills in a struct:

```go
type Customer struct {
	Name  string `head:"Name"`
	Stock *int64 `head:"In stock"` // nil if the cell is blank
	Paid  bool   `head:"Paid"`     // yes or no
}

for row, err := range filereader.Read[Customer](file) {
	row.Value    // a Customer
	row.Problems // cells that are not of the type of their field
}
```

| File | What is read |
|---|---|
| `.xlsx` | the first sheet. A date becomes `2026-12-31`, and a number is written without its currency or commas |
| CSV | values separated by commas, semicolons, tabs, or bars, in UTF-8 |
| JSON | a list of objects, or one object after another |

- The first row that is not blank contains the headings. Capitals, spaces, and punctuation in a heading are ignored, so
  `credit_limit` in JSON is read as `Credit limit`.
- Dates in a CSV are not converted, as `03/04/2026` is ambiguous. `validate.Day` accepts `2026-04-03`.
- A CSV or JSON file is read one row at a time. An Excel file is held in memory.

`Checked` reads all the rows and validates them before any is processed. If a row is not valid, it returns `Problems`, with
each problem by row and heading, and no rows. A corrected file can therefore be imported again without duplicates.

**To import a file into a feature:**

```sh
make import NAME=orders
```

This command asks for the fields: the name, the heading in the file, the type, and the limits of each. It then shows the
files that it would write, and writes them after confirmation:

| | |
|---|---|
| `internal/orders/import.go` | `ImportRow`, a struct with a field for each heading; `check`, its validation; and the action `Import` |
| `internal/orders/import_test.go` | a row that is accepted, and one that is not |
| `internal/cli/import_orders.go` | the command, `go run ./cmd/app import:orders orders.xlsx` |

**The generated action only logs each row.** The loop in `Import` has to be completed with what the feature does with a row,
such as saving it with `db.InTx`. The action allows only administrators and commands until this is changed, and can also be
called by a route or a [job](../jobs/README.md).

The answers can be read from a file, such as [`import.json`](../scaffold/testdata/import.json), with
`make import SPEC=import.json APPLY=1`.
