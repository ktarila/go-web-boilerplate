# audit

*In Symfony: Loggable (Gedmo or DoctrineExtensions).*

This package reads the audit log, which records who made each change, the time and address it
was made from, and the previous values.

The log is written by a Postgres trigger, so changes made by a command, a job, or `psql` are
also recorded. `postgres.InTx` provides the trigger with the name of the user or process that
is making the change.

| | |
|---|---|
| `audit.go` | `Note`, which records an event that changes no row, such as a download |
| `actions.go` | `Search`, which is used by the administration page and `audit:search` |

**To audit a table:** add the trigger to its migration, as described in [`db`](../../db), and give the table a
`Label` in the `Tables` of its module, which is what the page calls it.
