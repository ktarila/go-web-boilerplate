# db

*In Symfony: `migrations/` and the queries inside your repositories.*

The database, in SQL you write yourself. There are no entities: a table is
described once, in its migration.

| | |
|---|---|
| `migrations/` | the schema, in order. Each file has an `Up` and a `Down` |
| `queries/` | the SQL the app runs, one file per subject |
| `migrate.go` | applies the migrations. They are inside the binary |
| `dbtest/` | gives each test a migrated database of its own |

[sqlc](https://sqlc.dev) reads both folders and writes a Go function for each
query into [`internal/store`](../internal/store). It checks the SQL against the
migrations, so a misspelt column is found when you save, not when a page loads.

**To change the schema:** `make migration NAME=add_orders`, fill the file in,
then `make migrate`. Check that `go run ./cmd/app db:rollback` undoes it. Never
edit a migration that has run anywhere but your own machine.

**To add a query:** write it in `queries/`, then `make sqlc`:

```sql
-- name: GetTicket :one
SELECT * FROM tickets WHERE id = @id;
```

`:one` returns a row, `:many` a list, `:exec` only an error, and `:execrows` how
many rows changed. `@id` is a parameter; `sqlc.narg('id')` is one that may be
null. `make dev` runs sqlc for you whenever you save a `.sql` file.

**The audit trigger.** A table with this line has every change recorded, and
open pages hear of it at once. The argument lists columns to leave out:

```sql
CREATE TRIGGER tickets_audit AFTER INSERT OR UPDATE OR DELETE ON tickets
    FOR EACH ROW EXECUTE FUNCTION app.audit('id,created_at,updated_at');
```
