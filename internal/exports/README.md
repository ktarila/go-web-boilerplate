# exports

*In Symfony: a Messenger message and PhpSpreadsheet.*

This package exports a list to an Excel file. A request for an export adds a [job](../jobs) and returns
immediately. When the file is ready, the user is notified, and the download link is valid for one hour.

| | |
|---|---|
| `exports.go` | `Source`, which describes a list that a module can export |
| `actions.go` | requesting and opening an export |
| `jobs.go` | building the file |
| `audit.go` | the export of the audit log |

A source reads its rows with the `List` function of the module, on behalf of the user who requested the
export, and with the same `Search` struct as the page. The file therefore contains the rows that the user can
see on the page. A filter that the list does not have is refused.

**To export a list:** write an `Exports` method with `exports.List`, as in [`tickets/export.go`](../tickets/export.go),
pass it to `a.Exports.Add` in [`app`](../app), and add an `ExportButton` to the page with the page's `query`.
