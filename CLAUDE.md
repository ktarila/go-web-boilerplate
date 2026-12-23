# Boilerplate

A web application to clone and build on, for developers coming from Symfony.

Stack: Go (one binary: API, React app, worker, commands), Postgres with sqlc,
React and TypeScript.

## Never

- **Push.** Commit when a piece of work is done; push only when asked to, that time.
- **Add AI attribution** to commits or pull requests.
- **Widen who may do something** without a yes. Recommend it instead.
- **Edit generated code:** `internal/store/*.go`, `api/openapi.json`,
  `frontend/src/api/schema.d.ts`.

## Before building a feature

Ask about every gap in this table. No code until the answers are agreed.

| Step | Who does it | Who sees it | If "no" / rejected | Cancel, reopen, redo | Who is told |
|---|---|---|---|---|---|

## Where code goes

- `internal/<module>/`: `actions.go` holds every action the web, a command or a job
  calls, each with a doc comment; `voter.go` holds who may do it; types and helpers
  go in other files. The pattern is `internal/tickets`.
- HTTP handlers: `internal/server/api/<feature>.go`, with no rules in them.
- Commands: cobra, one file each, in `internal/cli`, listed in `commands` in `app.go`.
- React: `frontend/src/features/<feature>/`.
- Past about 500 lines, split a file by subject.
- Every folder in `internal/` has a README: what it is, its Symfony equivalent, how
  to add to it. Keep it true.
- Copy the closest existing module or screen before inventing a pattern.

## Always

- **Lists:** search, filter, sort and page in SQL (`count(*) OVER ()`, `LIMIT`,
  `OFFSET`). Filters live in the address (`useFilters`).
- **Permissions:** enforce in the route and the voter. Hide any link or button the
  person cannot use.
- **Jobs:** enqueue in the transaction that causes them, and make the handler safe to
  run twice.
- **One rule, one place:** a status, label or colour is worked out once and reused.
- **UI:** use the shared `Card`, `Table`, `Button` and `PageHeader`; colours only from
  `styles/theme.css`. Flat: no shadows or gradients. Check every page at phone width.

## Done means

1. The tests are written and `make check` passes.
2. You have walked it in a browser as each role, on desktop and phone width.
3. You have reviewed the diff for permissions and state changes.

## Commands

`make dev` · `make check` · `make test-db` (not `go test`, which skips the database
tests) · `make e2e` · `make sqlc` · `make openapi` · `make migration NAME=…`
