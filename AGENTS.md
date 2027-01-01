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
- **Frontend types** come from the Go routes (`make openapi`). `<Can op="addUser">`
  asks about a role; a record's `can` field carries the voter's answers, and `moves`
  the workflow transitions to show, with a `reason` on those the person cannot make yet.
- **Notifications:** `notify.WithRole` finds the people who hold that exact role, so ask
  for admins too if they should hear. `actor.Is` counts implied roles, so an admin is also a user.
- **Live updates:** a React Query key starts with the table's name, and the module's
  `Tables` says who hears of a change.

## Where to look

| To | Read |
|---|---|
| copy a whole feature | `internal/tickets`, `internal/server/api/tickets.go`, `frontend/src/features/tickets` |
| generate a feature, build one step by step, or remove the example | `docs/new-feature.md` |
| find where a Symfony concept lives | `docs/symfony-to-go.md` |
| use or change a package | the README in its folder |
| find an endpoint | `api/openapi.json`, by `operationId` |
| import a file of rows, or make a PDF | "Generate it first", below, then `internal/filereader/README.md` or `internal/pdf/README.md` |
| see which methods, files and queries a request, job or command ran (the Dev toolbar) | `internal/tracing/README.md` |
| run something in the background | `internal/tickets/jobs.go` |
| add states and transitions | `internal/tickets/workflow.go` |
| find a shared component | `frontend/src/components/ui`; `/app/design` shows them |
| put the app on a server | `deploy/server/README.md` |
| add a type of block to the website | `internal/cms/README.md` |

## Before building a feature

Ask about every gap in this table. No code until the answers are agreed.

| Step | Who does it | Who sees it | If "no" / rejected | Cancel, reopen, redo | Who is told |
|---|---|---|---|---|---|

## Generate it first

When one of these fits, run it and extend the result. Do not write by hand what it writes.

| For | Run | Then |
|---|---|---|
| a list, a form that adds and edits, deleting, and files on a record | `make feature SPEC=<file>.json` | read the migration, `make migrate`, and add what is missing |
| reading an Excel, CSV or JSON file into a feature that exists | `make import SPEC=<file>.json` | finish the loop in `internal/<feature>/import.go`, which only logs each row |
| PDFs, if there is no `internal/pdf` | `make add-gotenberg` | add `APP_GOTENBERG_URL` to `.env`, `make up`, and a template in `internal/pdf` |
| signing in with Google, Microsoft or another provider, if there is no `internal/social` | `make social-logins` | add `APP_ENCRYPTION_KEY` to `.env`, `make migrate`, and see `internal/social/README.md` |

- **Use a spec, not `NAME=`,** which asks its questions in a terminal. Copy one from
  `internal/scaffold/testdata`: `notices.json` and `products.json` for a feature, `import.json`
  for an import. `docs/new-feature.md` lists the values, and `docs/feature.schema.json` is the
  schema of a feature's spec.
- **The answers come from the person,** never from a guess: who may do what, the headings of
  the file, which fields are required, and their limits.
- **Without `APPLY=1`** it only shows the changes. Read them, then run it again with it.
- **Ask before `make add-gotenberg`:** it adds a service with an image of about 1 GB.

## Adding a feature

By hand, in this order; each step compiles before the next:

1. `make migration NAME=…`: the table, with the `app.audit` trigger. `make migrate`.
2. `db/queries/<feature>.sql`. `make sqlc`.
3. `internal/<feature>/`: `voter.go` (a voter for each kind of record), types, `Tables` and
   `New`, `actions.go`, `README.md`.
4. Wire it:
   - `internal/app/app.go`: the field, `New`, its `Tables` (who hears of a change, and its
     name in the audit log), and any workflow, `RegisterJobs`, settings and exports
   - `features` in `internal/arch_test.go`
5. `internal/server/api/<feature>.go`, added to `Routes` in `api.go`. `make openapi`.
6. `frontend/src/features/<feature>/`, its address in `frontend/src/routes/index.tsx`,
   its line in `frontend/src/components/layout/menu.ts`.
7. Tests with `apptest.New(t)`: each role allowed and refused, and invalid input. In
   `frontend/e2e/`: a spec that calls `checkPage`, and the menus in `pages.spec.ts`.
   `frontend/src/routes/pages.test.ts` fails on a page that no spec names.

These fail without a compile error:

- **No live updates:** the query key does not start with the table's name, or `Tables`
  gives it to other roles.
- **A form that loses what is being typed:** it is keyed by its record, which a live
  update replaces. Keep the form's own state.
- **An admin deciding on their own record:** a "never their own" rule in a voter asks
  `actor.IsSelf(owner)`, which also counts the admin behind somebody else's account.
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

## How code is laid out

Code is read far more often than it is written, so lay it out for the reader. `make fmt`
does all of this, and `make lint` fails without it: Prettier for the React app, and for Go
`gofmt` followed by `cmd/layout`, which breaks the long lines `gofmt` leaves alone.

- **100 columns** at most, 120 for the line of an `if`. Only a long string or a comment
  may pass them.
- **All on one line, or one to a line:** arguments, parameters, fields, and the rows of a
  table. Never some on one line and the rest on the next.
- **A closing bracket** goes under the start of the line that opened it.
- **One exception:** a call whose last argument is a function or a literal may end in it,
  as `db.InTx(ctx, actor, func(q *store.Queries) error {` does.
- **By hand:** if a call in an `if` has to be broken, make the call first and test its result
  on the next line. Give a long argument a name. Put a blank line between the steps of a
  function.

```go
// No: where does the first argument end?
return exports.List(exports.Source{Kind: "users", What: "users",
	Columns: columns,
}, s.List, func(u User) []string {
	return []string{u.Name, u.Email}
})

// Yes: each argument starts a line, and each bracket closes under the line that opened it.
return exports.List(
	exports.Source{
		Kind:    "users",
		What:    "users",
		Columns: columns,
	},
	s.List,
	func(u User) []string {
		return []string{u.Name, u.Email}
	},
)
```

## Always

- **Lists:** search, filter, sort and page in SQL (`count(*) OVER ()`, `LIMIT`,
  `OFFSET`). Filters live in the address (`useFilters`). What narrows a list is said once,
  in its `Search` struct: the route, the page and the spreadsheet all read it.
- **No N+1:** a page makes as many queries and requests for 500 rows as for 5.
  - Queries: never one for each row. Join, or ask for all with `WHERE id = ANY (@ids)`.
    `internal/loops_test.go` fails on a query in a loop.
  - Requests: a component shown in each row fetches nothing. Put what it needs in the answer of
    the list, or ask for all the rows at once.
  - Look at the Dev toolbar with a full page of rows. It warns of both.
- **Permissions:** enforce in the route and the voter. Hide any link or button the
  person cannot use, or disable it with the reason shown. A page asks `useCan('listUsers')`,
  never the name of a role.
- **Refusals:** show each field's with `fieldError`, beside it. One no form shows, and any
  other, appears in the corner by itself.
- **Logs:** `logger.WarnContext(ctx, …)`, never `logger.Warn(…)`, in anything a request or a job
  runs; a test fails on it. The context ties the line to its request, in the Dev toolbar and in production.
- **Traces:** never by hand. The shared modules and every `http.Client` record the steps, and a test fails if a
  feature imports `internal/tracing`. Pass the `ctx` on, and that is all.
- **Jobs:** enqueue in the transaction that causes them, and make the handler safe to
  run twice.
- **One rule, one place:** a status, label or colour is worked out once and reused. Numbers and
  dates are written by `frontend/src/lib/number.ts` and `date.ts`; ESLint refuses any other way.
- **Nothing to remember at each place:** what every request, query or page needs goes in the layer
  they all pass through, with a test that fails when something goes round it.
- **UI:** use the shared `Card`, `Table`, `Button` and `PageHeader`; colours only from
  `frontend/src/styles/theme.css`. Flat: no shadows or gradients. Check every page at phone width.

## Never

- **Push, or `make deploy`.** Commit when a piece of work is done; push or deploy only when asked to, that time.
- **Add AI attribution** to commits or pull requests.
- **Widen who may do something** without a yes. Recommend it instead.
- **Edit generated code:** `internal/store/*.go`, `api/openapi.json`,
  `frontend/src/api/schema.d.ts` and `limits.ts`.

## Done means

1. The tests are written, and `make check` and `make e2e` pass. CI runs both.
2. You have walked it in a browser as each role, on desktop and phone width.
3. You have reviewed the diff for permissions and state changes.

## Commands

`make dev` · `make feature` · `make import` · `make add-gotenberg` · `make social-logins` · `make fmt` · `make check` · `make test-db` (not `go test`, which skips the database
tests) · `make e2e` · `make backup` · `make restore BACKUP=…` · `make server-setup` · `make deploy` · `make sqlc` · `make openapi` · `make migration NAME=…`
