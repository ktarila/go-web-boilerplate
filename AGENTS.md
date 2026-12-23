# Boilerplate

A web application to clone and build on, for developers coming from Symfony.

Stack: Go (one binary: API, React app, worker, commands), Postgres with sqlc,
React and TypeScript. No web framework, so the conventions are the ones below.

## Architecture

A request goes down this path, and each layer calls only the next:

```
route table        internal/server/api/<feature>.go    who may call it, by role
  handler          same file                           reads JSON, calls one action
    action         internal/<module>/actions.go        validate, transaction, voter, change
      voter        internal/<module>/voter.go          who may do it to this record
      query        db/queries/<feature>.sql            sqlc makes internal/store from it
        trigger    app.audit() on the table            audit log, then live updates
```

Commands (`internal/cli`) and jobs call the same actions, so rules belong in the action.

- **Container:** `internal/app/app.go` makes every module once. A module is shared by
  all requests, so anything about one request is an argument.
- **An action** is `func (t *Tickets) Open(ctx, actor domain.Actor, in NewTicket) (Ticket, error)`.
- **Database:** `db.Read(ctx, fn)` is read-only; `db.InTx(ctx, actor, fn)` writes, and
  records the actor. An error returned from `fn` rolls it back.
- **Errors** become responses in one place, `internal/server/core`: `domain.FieldErrors`
  422, `domain.Rule("…")` 409, `domain.ErrForbidden` 403, `domain.ErrNotFound` 404.
- **Imports:** `internal/arch_test.go` enforces the layers. A feature imports only the
  features to its left in `features`.
- **Frontend types** come from the Go routes (`make openapi`). `<Can op="openTicket">`
  asks about a role; a record's `can` field carries the voter's answers, and `moves`
  the workflow transitions to show, with a `reason` on those the person cannot make yet.
- **Notifications:** `notify.WithRole` finds the people who hold that exact role, so ask
  for admins too if they should hear. `actor.Is` counts implied roles, so an admin is also an agent.
- **Live updates:** a React Query key starts with the table's name, and the table is in
  `Topics` in `internal/live/live.go`.

## Where to look

| To | Read |
|---|---|
| copy a whole feature | `internal/tickets`, `internal/server/api/tickets.go`, `frontend/src/features/tickets` |
| build one step by step, or remove the example | `docs/new-feature.md` |
| find where a Symfony concept lives | `docs/symfony-to-go.md` |
| use or change a package | the README in its folder |
| find an endpoint | `api/openapi.json`, by `operationId` |
| run something in the background | `internal/tickets/jobs.go` |
| add states and transitions | `internal/tickets/workflow.go` |
| find a shared component | `frontend/src/components/ui`; `/app/design` shows them |
| add a type of block to the website | `internal/cms/README.md` |

## Before building a feature

Ask about every gap in this table. No code until the answers are agreed.

| Step | Who does it | Who sees it | If "no" / rejected | Cancel, reopen, redo | Who is told |
|---|---|---|---|---|---|

## Adding a feature

In this order; each step compiles before the next:

1. `make migration NAME=…`: the table, with the `app.audit` trigger. `make migrate`.
2. `db/queries/<feature>.sql`. `make sqlc`.
3. `internal/<feature>/`: `voter.go`, types and `New`, `actions.go`, `README.md`.
4. Wire it:
   - `internal/app/app.go`: the field, `New`, and any `RegisterJobs`, settings and exports
   - `features` in `internal/arch_test.go`, and `Topics` in `internal/live/live.go`
   - `allWorkflows` in `internal/cli/workflow_dump.go`, if it has a workflow
   - its name in the audit log: `SUBJECTS` in `frontend/src/features/admin/changes.ts`
5. `internal/server/api/<feature>.go`, added to `Routes` in `api.go`. `make openapi`.
6. `frontend/src/features/<feature>/`, its address in `frontend/src/routes/index.tsx`,
   its line in `frontend/src/components/layout/menu.ts`.
7. Tests with `apptest.New(t)`: each role allowed and refused, and invalid input. In
   `frontend/e2e/`: a spec that calls `checkPage`, and the menus in `pages.spec.ts`.

These fail without a compile error:

- **No live updates:** the table is missing from `Topics`, or the query key does not
  start with its name.
- **403 for an admin:** every voter abstained. The subject is the `store` struct, and a
  pointer to it does not match.
- **An admin deciding on their own record:** a "never their own" rule in a voter compares
  the owner with `actor.UserID` and `actor.ImpersonatorID`.
- **Tests that pass without running:** `go test` skips the database tests; use
  `make test-db`.

## Where code goes

- `internal/<module>/`: `actions.go` holds every action the web, a command or a job
  calls, each with a doc comment; `voter.go` holds who may do it; types and helpers
  go in other files. The pattern is `internal/tickets`.
- HTTP handlers: `internal/server/api/<feature>.go`, with no rules in them.
- Commands: cobra, one file each, in `internal/cli`, listed in `commands` in `app.go`.
- React: `frontend/src/features/<feature>/`.
- Past about 500 lines, split a file by subject.
- Every folder in `internal/` has a README: what it is, its Symfony equivalent, how
  to add to it. Keep it true, and this file too.
- Copy the closest existing module or screen before inventing a pattern.

## Always

- **Lists:** search, filter, sort and page in SQL (`count(*) OVER ()`, `LIMIT`,
  `OFFSET`). Filters live in the address (`useFilters`).
- **Permissions:** enforce in the route and the voter. Hide any link or button the
  person cannot use, or disable it with the reason shown.
- **Jobs:** enqueue in the transaction that causes them, and make the handler safe to
  run twice.
- **One rule, one place:** a status, label or colour is worked out once and reused.
- **UI:** use the shared `Card`, `Table`, `Button` and `PageHeader`; colours only from
  `frontend/src/styles/theme.css`. Flat: no shadows or gradients. Check every page at phone width.

## Never

- **Push.** Commit when a piece of work is done; push only when asked to, that time.
- **Add AI attribution** to commits or pull requests.
- **Widen who may do something** without a yes. Recommend it instead.
- **Edit generated code:** `internal/store/*.go`, `api/openapi.json`,
  `frontend/src/api/schema.d.ts`.

## Done means

1. The tests are written, and `make check` and `make e2e` pass. CI runs both.
2. You have walked it in a browser as each role, on desktop and phone width.
3. You have reviewed the diff for permissions and state changes.

## Commands

`make dev` · `make check` · `make test-db` (not `go test`, which skips the database
tests) · `make e2e` · `make sqlc` · `make openapi` · `make migration NAME=…`
