# db

*In Symfony: `migrations/` and the queries inside repositories.*

This folder contains the database schema and queries, written in SQL. There are no
entity classes. Each table is described in its migration.

| | |
|---|---|
| `migrations/` | the schema, in order. Each file has an `Up` and a `Down` section |
| `queries/` | the SQL used by the application, with one file per subject |
| `migrate.go` | applies the migrations, which are embedded in the binary |
| `dbtest/` | gives each test its own migrated database |

[sqlc](https://sqlc.dev) reads both folders and generates a Go function for each query in
[`internal/store`](../internal/store). The SQL is checked against the migrations, so a
misspelt column is reported when the code is generated.

**To change the schema:** run `make migration NAME=add_orders`, complete the new file, and
run `make migrate`. The `Down` section can be tested with `go run ./cmd/app db:rollback`. A
migration that has been applied to a shared database should not be edited.

**To add a query:** write it in `queries/` and run `make sqlc`:

```sql
-- name: GetUser :one
SELECT * FROM users WHERE id = @id;
```

`:one` returns a row, `:many` returns a list, `:exec` returns an error value, and `:execrows`
returns the number of rows changed. `@id` is a parameter, and `sqlc.narg('id')` is a
parameter that may be null. While `make dev` is running, sqlc runs whenever a `.sql` file is
saved.

**The audit trigger.** Changes to a table that has this trigger are recorded in the audit
log and announced to open pages. The argument lists the columns to leave out:

```sql
CREATE TRIGGER cms_pages_audit AFTER INSERT OR UPDATE OR DELETE ON cms_pages
    FOR EACH ROW EXECUTE FUNCTION app.audit('updated_at,published_files');
```
