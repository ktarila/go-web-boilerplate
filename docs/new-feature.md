# Build a feature

This guide describes how to build a small feature, **notices**, from the table to the page. An editor posts a
notice, signed-in users read it, and its author or an administrator removes it.

A feature like this one can also be generated, as described in [Generating a feature](#generating-a-feature). The steps
below explain what is generated, and how to write a feature that differs from it. The guide also describes
[adding a field](#changing-a-feature) later, [importing a file](#importing-a-file), and [making a PDF](#making-a-pdf).

The code below has been run and can be used as it is, or adapted for another feature. For a larger feature,
[`internal/tickets`](../internal/tickets) is a more suitable example to copy.

Before writing code, it is useful to write down **who can read, create, and remove** a record. These rules determine
the access of the routes, the voter, and the tests.

The steps are the table, queries, voter, module, wiring, routes, page, and tests. While `make dev` is running, the
application is rebuilt after each file is saved.

## 1. The table

```sh
make migration NAME=notices
```

This command creates the file and chooses its number. In Symfony, the entity is changed and the migration is generated
from it. In this project, the migration is written by hand.

New file `db/migrations/00010_notices.sql`:

```sql
-- Notices to everyone who signs in.

-- +goose Up
CREATE TABLE notices (
    id         uuid PRIMARY KEY,
    author_id  uuid NOT NULL REFERENCES users (id),
    title      text NOT NULL CHECK (title <> ''),
    body       text NOT NULL CHECK (body <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notices_created_idx ON notices (created_at DESC);
-- Every change goes to the audit log, and open pages hear of it.
CREATE TRIGGER notices_audit AFTER INSERT OR UPDATE OR DELETE ON notices
    FOR EACH ROW EXECUTE FUNCTION app.audit('id,created_at');

-- +goose Down
DROP TABLE notices;
```

```sh
make migrate
```

IDs are created in Go with `domain.NewID()`, and times are stored as `timestamptz`.

## 2. The queries

New file `db/queries/notices.sql`:

```sql
-- name: ListNotices :many
SELECT sqlc.embed(n), u.name AS author_name
FROM notices n JOIN users u ON u.id = n.author_id
ORDER BY n.created_at DESC, n.id
LIMIT 50;

-- name: GetNotice :one
SELECT * FROM notices WHERE id = @id;

-- name: InsertNotice :exec
INSERT INTO notices (id, author_id, title, body) VALUES (@id, @author_id, @title, @body);

-- name: DeleteNotice :exec
DELETE FROM notices WHERE id = @id;
```

```sh
make sqlc
```

The generated functions are in `internal/store/notices.sql.go`. If sqlc reports an error, a common cause is a misspelt
table or column name. The generated files should be committed with the change.

## 3. The voter

A voter decides whether a user may perform an action on a record.

New file `internal/notices/voter.go`:

```go
package notices

import (
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Delete takes a notice down.
const Delete authz.Action = "notice.delete"

// may asks Vote: may.Check to enforce its answer, may.Can to show it.
var may = authz.NewVoter(Vote)

// Vote answers for notices: its author may take one down, and so may an admin.
func Vote(actor domain.Actor, action authz.Action, notice store.Notice) authz.Answer {
	if action != Delete {
		return authz.Deny("")
	}
	if actor.Is(domain.RoleAdmin) || (actor.UserID != "" && notice.AuthorID == actor.UserID) {
		return authz.Grant
	}
	return authz.Deny("Only its author or an admin may take a notice down.")
}
```

The reason is shown to the user. If it is empty, a general message is shown.

## 4. The module

The module is equivalent to a service, and the arguments of `New` are its dependencies.

New file `internal/notices/notices.go`:

```go
// Package notices is short messages to everyone who signs in.
package notices

import (
	"context"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Notices is the module.
type Notices struct {
	db *postgres.DB
}

// Tables are the module's: who hears of a change, and their names in the audit log.
var Tables = []domain.Table{{Name: "notices", Label: "Notice", Heard: domain.Everyone}}

// New makes the module.
func New(db *postgres.DB) *Notices {
	return &Notices{db: db}
}

// Notice is one notice, as the person looking sees it.
type Notice struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
	CanDelete bool      `json:"canDelete"`
}

// NewNotice is what an editor types.
type NewNotice struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// List is the latest notices, for anyone signed in.
func (n *Notices) List(ctx context.Context, actor domain.Actor) ([]Notice, error) {
	out := []Notice{}
	err := n.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListNotices(ctx)
		for _, r := range rows {
			out = append(out, Notice{
				ID:        r.Notice.ID,
				Title:     r.Notice.Title,
				Body:      r.Notice.Body,
				Author:    r.AuthorName,
				CreatedAt: r.Notice.CreatedAt,
				CanDelete: may.Can(actor, Delete, r.Notice),
			})
		}
		return err
	})
	return out, err
}

// Post puts up a notice. For editors.
func (n *Notices) Post(ctx context.Context, actor domain.Actor, in NewNotice) error {
	if actor.UserID == "" || !actor.Is(domain.RoleEditor) {
		return domain.ErrForbidden
	}
	v := validate.New()
	v.Text("title", &in.Title, validate.Required, validate.Max(120))
	v.Text("body", &in.Body, validate.Required, validate.Max(2000))
	if err := v.Err(); err != nil {
		return err
	}
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		return q.InsertNotice(ctx, store.InsertNoticeParams{
			ID:       domain.NewID(),
			AuthorID: actor.UserID,
			Title:    in.Title,
			Body:     in.Body,
		})
	})
}

// Delete takes a notice down. For its author, or an admin.
func (n *Notices) Delete(ctx context.Context, actor domain.Actor, id string) error {
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		notice, err := q.GetNotice(ctx, id)
		if err != nil {
			return err
		}
		if err := may.Check(actor, Delete, notice); err != nil {
			return err
		}
		return q.DeleteNotice(ctx, id)
	})
}
```

An action that changes data validates the input, opens a transaction, loads the record, asks the voter, and makes the
change. If an error is returned inside the transaction, the changes are not saved.

- `CanDelete` is the answer of the voter. It is sent with the notice so that the page can hide the button.
- If two users may change the same record at the same time, the record should be loaded with `FOR UPDATE`, as in
  `LockRefreshToken`.
- Work that can be done later, such as sending emails, is added with `jobs.Enqueue` inside the same transaction. `Ask` in
  `exports/actions.go` is an example.

New file `internal/notices/README.md`:

```md
# notices

*In Symfony: an entity, repository, service, and voter.*

This package manages short messages to signed-in users. An editor posts a notice, and its author or an
administrator removes it.
```

## 5. Wiring

Services are not discovered automatically, so the new module has to be registered. This requires four lines in two files.

In `internal/app/app.go`, add a field to `App` and the line that creates the module:

```go
	Notices *notices.Notices
```

```go
	a.Notices = notices.New(db)
```

In the same file, add its tables to the list in `Tables`:

```go
		notices.Tables,
```

A comment that starts with `make feature adds` marks each of these places.

In `internal/arch_test.go`, add the module to the features:

```go
var features = []string{
	"users",
	"tickets",
	"notices",
}
```

## 6. The routes

New file `internal/server/api/notices.go`:

```go
package api

import (
	"net/http"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/notices"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

func (h *Handlers) noticeRoutes() route.Table {
	editors := []domain.Role{domain.RoleEditor}
	return route.Table{
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/notices",
			Auth:    route.AuthRequired,
			Access:  route.AnyUser,
			Handler: h.listNotices,
			Doc: route.Doc{
				OperationID: "listNotices",
				Summary:     "The latest notices.",
				Response:    []notices.Notice{},
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/notices",
			Auth:    route.AuthRequired,
			Access:  editors,
			Handler: h.postNotice,
			Doc: route.Doc{
				OperationID: "postNotice",
				Summary:     "Put up a notice.",
				Request:     notices.NewNotice{},
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/api/v1/notices/{id}",
			Auth:    route.AuthRequired,
			Access:  editors,
			Handler: h.deleteNotice,
			Doc: route.Doc{
				OperationID: "deleteNotice",
				Summary:     "Take a notice down: its author, or an admin.",
				Status:      http.StatusNoContent,
			},
		},
	}
}

func (h *Handlers) listNotices(w http.ResponseWriter, r *http.Request) {
	out, err := h.App.Notices.List(r.Context(), core.Actor(r))
	h.answer(w, r, out, err)
}

func (h *Handlers) postNotice(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[notices.NewNotice](w, r); ok {
		h.done(w, r, h.App.Notices.Post(r.Context(), core.Actor(r), in))
	}
}

func (h *Handlers) deleteNotice(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Notices.Delete(r.Context(), core.Actor(r), r.PathValue("id")))
}
```

In `internal/server/api/api.go`, add `h.noticeRoutes()` to the list in `Routes`.

```sh
make openapi
```

This command generates the OpenAPI document and the React types from the routes. The routes can be tested at
http://localhost:8090/api/docs/.

## 7. The page

New file `frontend/src/features/notices/NoticesPage.tsx`:

```tsx
import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Trash2 } from 'lucide-react'
import { api, body, type Schema } from '@/api/client'
import { fieldError } from '@/api/query-client'
import { Can } from '@/auth/can'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { EmptyState } from '@/components/ui/EmptyState'
import { TextAreaField, TextField } from '@/components/ui/Field'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { When } from '@/components/ui/When'

export function NoticesPage() {
  const notices = useQuery({
    queryKey: ['notices'],
    queryFn: () => body(api.GET('/api/v1/notices')),
  })
  return (
    <div className="flex flex-col gap-4">
      <PageHeader title="Notices" description="News for everyone here" />
      <Can op="postNotice">
        <PostNotice />
      </Can>
      <Loaded query={notices}>
        {(all) =>
          all.length === 0 ? (
            <Card>
              <EmptyState title="No notices" />
            </Card>
          ) : (
            all.map((n) => <Notice key={n.id} notice={n} />)
          )
        }
      </Loaded>
    </div>
  )
}

function Notice({ notice: n }: { notice: Schema['Notice'] }) {
  const queryClient = useQueryClient()
  const remove = useMutation({
    mutationFn: () => api.DELETE('/api/v1/notices/{id}', { params: { path: { id: n.id } } }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['notices'] }),
  })
  return (
    <Card
      title={n.title}
      description={n.author}
      actions={
        n.canDelete && (
          <Button
            variant="secondary"
            aria-label={`Take down ${n.title}`}
            disabled={remove.isPending}
            onClick={() => {
              remove.mutate()
            }}
          >
            <Trash2 className="size-4" aria-hidden />
          </Button>
        )
      }
    >
      <p className="whitespace-pre-line">{n.body}</p>
      <p className="mt-2 text-[13px] text-fg-3">
        <When at={n.createdAt} />
      </p>
    </Card>
  )
}

const EMPTY = { title: '', body: '' }

function PostNotice() {
  const queryClient = useQueryClient()
  const [notice, setNotice] = useState(EMPTY)
  const post = useMutation({
    mutationFn: () => api.POST('/api/v1/notices', { body: notice }),
    onSuccess: async () => {
      setNotice(EMPTY)
      await queryClient.invalidateQueries({ queryKey: ['notices'] })
    },
  })
  return (
    <Card title="Post a notice">
      <form
        noValidate
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          post.mutate()
        }}
      >
        <TextField
          label="Title"
          value={notice.title}
          error={fieldError(post.error, 'title')}
          onChange={(e) => {
            setNotice({ ...notice, title: e.target.value })
          }}
        />
        <TextAreaField
          label="Message"
          value={notice.body}
          error={fieldError(post.error, 'body')}
          onChange={(e) => {
            setNotice({ ...notice, body: e.target.value })
          }}
        />
        <Button type="submit" className="self-end" disabled={post.isPending}>
          Post
        </Button>
      </form>
    </Card>
  )
}
```

`fieldError` returns the validation message for a field. Messages for fields that the form does not show appear in a
notification. As the key of the query starts with the name of the table, the page is
updated automatically when another user posts a notice.

In `frontend/src/routes/index.tsx`, add the address of the page above the comment that marks the place:

```tsx
                  {
                    path: 'notices',
                    ...page(
                      async () => (await import('@/features/notices/NoticesPage')).NoticesPage,
                    ),
                  },
```

In `frontend/src/components/layout/menu.ts`, add the page to the menu, and add `Megaphone` to the imported icons:

```ts
      { to: '/app/notices', needs: 'listNotices', label: 'Notices', icon: Megaphone },
```

## 8. The tests

New file `internal/notices/notices_test.go`:

```go
package notices_test

import (
	"errors"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/notices"
)

func TestANotice(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("editor@example.com", domain.RoleEditor)
	a.User("other@example.com", domain.RoleEditor)
	a.User("member@example.com", domain.RoleMember)
	_, editor := a.SignIn("editor@example.com")
	_, other := a.SignIn("other@example.com")
	_, member := a.SignIn("member@example.com")

	news := notices.NewNotice{Title: "Closed on Friday", Body: "It is a holiday."}
	if err := a.Notices.Post(ctx, member, news); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a member posted: %v", err)
	}
	var fields domain.FieldErrors
	if err := a.Notices.Post(ctx, editor, notices.NewNotice{Title: " "}); !errors.As(err, &fields) || len(fields) != 2 {
		t.Errorf("an empty one: %v", err)
	}
	if err := a.Notices.Post(ctx, editor, news); err != nil {
		t.Fatal(err)
	}

	list, err := a.Notices.List(ctx, member)
	if err != nil || len(list) != 1 || list[0].Title != news.Title || list[0].CanDelete {
		t.Fatalf("a member sees %+v, %v", list, err)
	}
	var refused *domain.RuleError
	if err := a.Notices.Delete(ctx, other, list[0].ID); !errors.As(err, &refused) {
		t.Errorf("another editor took it down: %v", err)
	}
	if err := a.Notices.Delete(ctx, editor, list[0].ID); err != nil {
		t.Error(err)
	}
}
```

```sh
make check
```

`make check` runs the lint, the tests, and the build. CI also runs the browser tests, which can be run with `make e2e`.
The Go tests should be run with `make check` or `make test-db`, as `go test ./...` skips the tests that need the database.

## Generating a feature

```sh
make feature NAME=notices
```

This command asks for the fields of the feature, and for who may see, add, edit, and delete a record. It then shows the files
that would be written or changed, and writes them after confirmation. No question has a default answer. After it has run,
the migration should be read before it is applied with `make migrate`.

The answers can also be read from a file, such as
[`notices.json`](../internal/scaffold/testdata/notices.json):

```sh
make feature SPEC=notices.json           # shows what would change
make feature SPEC=notices.json APPLY=1   # writes it
```

| Answer | Allowed values |
|---|---|
| `view` | `everyone` who is signed in, or a role |
| `create` | a role |
| `verb` | one word for adding a record, such as `post`. It names the button and the operation of the API |
| `edit`, `delete` | `nobody`, `author`, a role, or an author and a role, such as `author or admin` |
| `notify` | `nobody`. Open lists are updated automatically |
| `type` of a field | `text`, `long text`, `whole number`, `decimal`, `yes or no`, `date`, `choice`, or `files` |

[`feature.schema.json`](feature.schema.json) is the JSON Schema of the file. With its address on the first line, an editor
such as VS Code suggests the answers and marks those that are not allowed. The address is relative to the file, so this
is for one in the root of the project:

```json
{
  "$schema": "./docs/feature.schema.json",
  "name": "notices"
}
```

The command also checks what a schema cannot express, such as whether the role that adds a record also sees the list.

Each field also requires its limits, such as the maximum length of a text. An example of each type is in
[`products.json`](../internal/scaffold/testdata/products.json). The first field has to be a required text, as it is the
name of the record in the list.

The generated feature has a list with search, sorting, and pages, a form that adds and edits, and tests for each role. The list has a column
for each of the first four fields after the name, and shows the others beneath the name. If someone else has changed
a record while it was being edited, the edit is refused, so that their change is not lost. Workflows, notifications, background jobs, and lists in which each user sees only their own records are not generated.
They have to be added by hand, and the command stops if the file contains them.

The generated code belongs to the project, and running the command again does not change it.
To add a field later, see [Changing a feature](#changing-a-feature).

### Files on a record

A field of the type `files` holds one or more uploaded files:

```json
{ "name": "photos", "label": "Photos", "type": "files", "required": false, "accept": ["pictures"], "most": "3", "megabytes": 5 }
```

| Answer | Allowed values |
|---|---|
| `accept` | any of `pictures`, `PDFs`, and `spreadsheets`. The type is read from the content of the file, not from its name |
| `most` | how many files a record may have, from `"1"` to `"20"` |
| `megabytes` | the size of one file, from 1 to 25 |

A file is uploaded when it is chosen, and is attached when the form is saved. A file that is not attached is removed after a
day. Everyone who sees the list can download the files, and whoever may add or edit a record can upload them. Files that
are taken off a record, and the files of a deleted record, are removed, and the audit log shows the change.

To add files to a feature that already exists, follow [`internal/files`](../internal/files/README.md).

## Changing a feature

`make feature` and `make import` only write a new feature or import. If the name is already in use, `make feature` lists
what exists and changes nothing. A field is therefore added by hand. This example adds an optional `place` to the notices.

**1. The migration.** If the table's own migration has not been applied anywhere, add the column there. Otherwise, write a
new one with `make migration NAME=add_place_to_notices`, as a migration that has been applied is not run again:

```sql
-- +goose Up
ALTER TABLE notices ADD COLUMN place text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE notices DROP COLUMN place;
```

A required column needs a value for the records that already exist. Then run `make migrate`.

**2. The queries.** In `db/queries/notices.sql`, add the column to `InsertNotice` and `UpdateNotice`, and to the search or
sorting of `ListNotices` if it is needed there. Then run `make sqlc`.

**3. The module.**

- `internal/notices/notices.go`: add the field to `Notice`, `NewNotice`, and `shown`. `EditNotice` contains `NewNotice`, so
  it needs no change.
- `internal/notices/actions.go`: add the rule to `check`, and the value to the parameters of **both** `Post` and `Edit`.

Then run `make openapi`. The handlers do not change.

**4. The page.** Add the field to `EMPTY`, `typed`, and the form in `NoticeForm.tsx`, and to the columns in
`NoticesPage.tsx`.

**5. The tests.** In `internal/notices/notices_test.go`, add the field to `example` and `changed`, and check it where the
other fields are checked, after adding and after editing. Then run `make check` and `make e2e`.

The TypeScript compiler reports a field that is missing from `EMPTY` or `typed`. **The Go compiler does not report one that
is missing from `Post`, `Edit`, or `shown`:** the form is accepted, and the field is empty. Only the test finds this.

## Importing a file

```sh
make import NAME=notices
```

This command adds an import to a feature that already exists. It asks for the fields of a row: the name, the heading in the
file, the type, and the limits of each. It then shows the files that would be written, and writes them after confirmation.
The answers can also be read from a file:

```json
{
  "feature": "notices",
  "fields": [
    { "name": "title", "label": "Title", "type": "text", "required": true, "max": 120 },
    { "name": "body", "label": "Message", "type": "long text", "required": true, "max": 2000 },
    { "name": "author", "label": "Author email", "type": "text", "required": true, "max": 200 }
  ]
}
```

```sh
make import SPEC=import.json           # shows what would change
make import SPEC=import.json APPLY=1   # writes it
```

`label` is the heading in the file, and the types are those in the table above, except `files`. An example of each is in
[`import.json`](../internal/scaffold/testdata/import.json). The command writes `internal/notices/import.go`, its test, and a
command that reads an Excel, CSV, or JSON file:

```sh
go run ./cmd/app import:notices notices.xlsx
```

If a row is not valid, the file is refused, and each problem is listed by row and heading. **Until it is changed, the import
only logs each row.** To save the rows, replace the loop at the end of `Import`:

```go
	err = m.db.InTx(ctx, actor, func(q *store.Queries) error {
		for _, row := range rows {
			in := row.Value
			author, err := q.GetUserByEmail(ctx, in.Author)
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.Rule(fmt.Sprintf("Row %d: no user has the email %s.", row.Number, in.Author))
			}
			if err != nil {
				return err
			}
			err = q.InsertNotice(ctx, store.InsertNoticeParams{
				ID:       domain.NewID(),
				AuthorID: author.ID,
				Title:    in.Title,
				Body:     in.Body,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(rows), nil
```

- The rows are saved in one transaction, so either all of them are saved or none.
- The author is read from the file, as a command does not have a user account. In a route, `actor.UserID` can be used.
- The generated test has to create the module with `apptest.New(t)` once rows are saved, as it then needs the database.
- Only administrators and commands can import until the check at the start of `Import` is changed.

[`internal/filereader`](../internal/filereader/README.md) can also be used directly, to read a file without generating code.

## Making a PDF

```sh
make add-gotenberg
```

This command adds [Gotenberg](https://gotenberg.dev), a Docker service that prints HTML with Chromium, and `internal/pdf`,
which uses it. It is not included from the start, as the image is about 1 GB. After it has run:

1. Add `APP_GOTENBERG_URL=http://127.0.0.1:3040` to `.env`.
2. Run `make up`, which downloads and starts the service, and `make doctor`, which checks it.

A document is a template in `internal/pdf` with only the content of the body, such as `notice.html`:

```html
<p>{{.Body}}</p>
<p>Posted by {{.Author}}</p>
```

```go
err := a.PDF.Template(ctx, w, notice.Title, "notice.html", notice) // a template, whose data is escaped
err := a.PDF.HTML(ctx, w, "Receipt 1042", "<p>Paid in full.</p>")  // HTML as it is
```

Both write the PDF to `w`, in the layout of `base.html`, which has the title, the date, and the styles. `HTML` does not escape
its body, so text that was typed by a user should be passed to `Template`. The README in `internal/pdf` describes images,
page breaks, and production.

## Signing in with Google or Microsoft

```sh
make social-logins
```

This command adds `internal/social`, which signs people in with an account that they have elsewhere, and `internal/vault`,
which encrypts the secrets of the providers in the database. After it has run:

1. Add the line of `APP_ENCRYPTION_KEY` in `.env.example` to `.env`. The application does not start without it. In
   production, use a key of its own, made with `openssl rand -base64 48`, and keep a copy.
2. Run `make migrate`.
3. As an administrator, open *Social logins* (`/admin/social`). For each provider, the page has the callback URL to copy, a link to
   where the client ID and secret are made, and a switch.

Someone who already has an account is linked to it by email address. Someone without one is refused, unless
*Create accounts on first sign-in* is on for that provider: they then receive an account with only the member role. The README
in `internal/social` describes the rules, and how to add another provider, which takes one Go file and a line in a list.

## Common errors

| Error | Cause |
|---|---|
| `internal/notices has no README.md` | each folder in `internal/` requires a README |
| the application stops at startup and names a route | the route does not declare who may call it, or an `OperationID` is used twice |
| `a database write must say who is acting` | an empty `domain.Actor` was passed to `InTx` |
| `cannot execute INSERT in a read-only transaction` | data was changed inside `db.Read`. `db.InTx` should be used |
| `notices is announced, but no module's Tables says who hears of it` | the table has the audit trigger, and is missing from the module's `Tables`, or these from `Tables` in `app.go` |
| `api/openapi.json` is out of date | `make openapi` has to be run |
| `… was not imported`, with a list of rows | the rows are not valid. Nothing was imported, so the file can be corrected and imported again |
| `APP_ENCRYPTION_KEY must be at least 32 random characters` | the line in `.env.example` is not in `.env`, after `make social-logins` |
| PDFs are off in `make doctor` | `APP_GOTENBERG_URL` is not in `.env` |
| a page is not updated automatically | the query key does not start with the name of the table, or `Tables` gives it to other roles |

## Removing the example

A new project can be started without the tickets feature, with `make init … PRESET=cms`, or
`PRESET=standard`, which leaves out the website too. In a project that was started
with it, the feature can be deleted when it is no longer needed:

```sh
git rm -r internal/tickets frontend/src/features/tickets frontend/e2e/tickets.spec.ts
git rm db/migrations/00009_tickets.sql db/queries/tickets.sql internal/store/tickets.sql.go
git rm internal/server/api/tickets.go internal/server/api/options.go internal/cli/db_seed_tickets.go
```

The code that refers to the feature then has to be removed. The references in the first table are reported by the compiler, after
running `make sqlc`, `go vet ./...`, and `make web-check`:

| File | Code to remove or change |
|---|---|
| `internal/app/app.go` | the field, `tickets.New`, and its tables, workflow, settings, exports, and jobs |
| `internal/server/api/api.go` | `h.ticketRoutes()` |
| `internal/cli/db_seed.go` | the call that adds the sample tickets |
| `frontend/src/routes/index.tsx`, `components/layout/menu.ts` | the two addresses, and the line in the menu |
| `frontend/src/features/app/TodayPage.tsx` | the tickets on the dashboard |
| `frontend/src/components/ui/Exports.tsx` | the name of the list |
| `frontend/src/components/ui/SearchSelect.tsx` | the component, which only the tickets use |

The references in the second table are text or lists, so the compiler does not report them:

| File | Code to remove or change |
|---|---|
| `internal/arch_test.go` | `features`, and the examples in `TestImportRules` |
| `internal/exports/exports_test.go`, `internal/settings/settings_test.go` | the test cases for tickets |
| `frontend/src/features/admin/SettingsPage.tsx` | the settings area |
| `frontend/e2e/pages.spec.ts` | the menu shown to each role |
| `AGENTS.md` | the references to tickets, which should name a feature of the application instead |
| `internal/domain/roles.go`, `frontend/src/lib/roles.ts` | the `agent` role, if it is not needed |

The migration can be deleted if the database will be created again with `make db-reset`. For an application that is already in use,
a new migration that drops the tables should be written instead.
