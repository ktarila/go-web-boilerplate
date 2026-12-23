# exports

*In Symfony: a Messenger message and PhpSpreadsheet.*

Turns a list into an Excel file, in the background. Asking queues a
[job](../jobs) and answers at once. When the file is ready the person is told,
and the link works for an hour.

| | |
|---|---|
| `exports.go` | `Source`: what a module offers |
| `actions.go` | asking for one, and opening it |
| `jobs.go` | building the file |
| `audit.go` | the audit log's own export |

A source reads its rows with the module's own `List`, as the person who asked, so
a spreadsheet never holds a row its owner could not see on the page.

**To export a list:** write an `Exports` method, as in
[`tickets/export.go`](../tickets/export.go), pass it to `a.Exports.Add` in
[`app`](../app), and put an `ExportButton` on the page.
