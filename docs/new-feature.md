# Build a feature

This walks through a small feature from the table to the page: **notices**. An
editor posts a notice, everyone signed in reads it, and its author or an admin
takes it down.

Every line below has been run. Type it in as it is, or put your own feature in its
place. For anything larger, the thing to copy is [`internal/tickets`](../internal/tickets).

Before any code, write down **who reads, who writes, who removes**. Those three
sentences become the route's access, the voter and the tests.

The order: table → queries → voter → module → wiring → routes → page → tests.

With `make dev` running, each step is built as you save it.

## 1. The table

```sh
make migration NAME=notices
```

This makes the file; the number is chosen for you. In Symfony you would change an
entity and have the migration written. Here the migration is the source.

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

Ids are made in Go with `domain.NewID()`. Times are always `timestamptz`.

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

Look at `internal/store/notices.sql.go`: those are the functions you now have. If
sqlc refuses the SQL, a table or column name is usually misspelt. Commit what it
writes, along with your change.

## 3. The voter

A voter answers "may this person do this to that record?".

New file `internal/notices/voter.go`:

```go
package notices

import (
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Delete takes a notice down. The subject is the store.Notice.
const Delete authz.Action = "notice.delete"

// Vote answers for notices: its author may take one down, and so may an admin.
func Vote(actor domain.Actor, action authz.Action, subject any) authz.Answer {
	notice, ok := subject.(store.Notice)
	if !ok || action != Delete {
		return authz.Abstain
	}
	if actor.Is(domain.RoleAdmin) || (actor.UserID != "" && notice.AuthorID == actor.UserID) {
		return authz.Grant
	}
	return authz.Deny("Only its author or an admin may take a notice down.")
}
```

The reason is shown to the person. Leave it empty for a plain "not allowed".

## 4. The module

This is the service. Its arguments are its dependencies.

New file `internal/notices/notices.go`:

```go
// Package notices is short messages to everyone who signs in.
package notices

import (
	"context"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Notices is the module.
type Notices struct {
	db      *postgres.DB
	decider *authz.Decider
}

// New makes the module.
func New(db *postgres.DB, decider *authz.Decider) *Notices {
	return &Notices{db: db, decider: decider}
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
			out = append(out, Notice{ID: r.Notice.ID, Title: r.Notice.Title, Body: r.Notice.Body, Author: r.AuthorName,
				CreatedAt: r.Notice.CreatedAt, CanDelete: n.decider.Can(actor, Delete, r.Notice)})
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
		return q.InsertNotice(ctx, store.InsertNoticeParams{ID: domain.NewID(), AuthorID: actor.UserID, Title: in.Title, Body: in.Body})
	})
}

// Delete takes a notice down. For its author, or an admin.
func (n *Notices) Delete(ctx context.Context, actor domain.Actor, id string) error {
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		notice, err := q.GetNotice(ctx, id)
		if err != nil {
			return err
		}
		if err := n.decider.Check(actor, Delete, notice); err != nil {
			return err
		}
		return q.DeleteNotice(ctx, id)
	})
}
```

Every action has the same shape: check what was typed, open a transaction, load
the record, ask the voter, make the change. Return an error anywhere inside the
transaction and nothing is saved.

- `CanDelete` is the voter's answer, sent along so the page knows whether to show
  the button.
- If two people could change the same record at once, load it with `FOR UPDATE`, as
  `LockTicket` does.
- To do something later, such as emailing everyone, call `jobs.Enqueue` inside the
  same transaction. `Open` in `tickets/actions.go` shows how.

New file `internal/notices/README.md`:

```md
# notices

*In Symfony: an entity, repository, service and voter.*

Short messages to everyone who signs in. An editor posts one; its author or an
admin takes it down.
```

## 5. Wiring

There is no container to find your service, so say that it exists. Four lines, in
three files.

In `internal/app/app.go`, a field on `App`, and the line that makes it:

```go
	Notices *notices.Notices
```

```go
	a.Notices = notices.New(db, authz.NewDecider(notices.Vote))
```

In `internal/arch_test.go`, add it to the features:

```go
var features = []string{"users", "tickets", "notices"}
```

In `internal/live/live.go`, say who hears when the table changes, in `Topics`:

```go
	"notices": everyone,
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
		{Method: http.MethodGet, Path: "/api/v1/notices", Auth: route.AuthRequired, Access: route.AnyUser, Handler: h.listNotices,
			Doc: route.Doc{OperationID: "listNotices", Summary: "The latest notices.", Response: []notices.Notice{}}},
		{Method: http.MethodPost, Path: "/api/v1/notices", Auth: route.AuthRequired, Access: editors, Handler: h.postNotice,
			Doc: route.Doc{OperationID: "postNotice", Summary: "Put up a notice.", Request: notices.NewNotice{}, Status: http.StatusNoContent}},
		{Method: http.MethodDelete, Path: "/api/v1/notices/{id}", Auth: route.AuthRequired, Access: editors, Handler: h.deleteNotice,
			Doc: route.Doc{OperationID: "deleteNotice", Summary: "Take a notice down: its author, or an admin.", Status: http.StatusNoContent}},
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

That writes the OpenAPI document and the React types from what you declared. Try
the route at http://localhost:8090/api/docs/.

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

`fieldError` puts the validator's message under the right field. Because the
query's key starts with the table's name, the page updates by itself when someone
else posts.

Its address, in `frontend/src/routes/index.tsx`, beside the tickets:

```tsx
                  {
                    path: 'notices',
                    ...page(
                      async () => (await import('@/features/notices/NoticesPage')).NoticesPage,
                    ),
                  },
```

Its line in the menu, in `frontend/src/components/layout/menu.ts` (and add
`Megaphone` to the icons imported at the top):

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

`make check` runs everything CI does. Use it, or `make test-db`, rather than
`go test ./...`, which skips every test that needs the database.

## If something goes wrong

| What you see | Why |
|---|---|
| `internal/notices has no README.md` | every folder says what it is for |
| the app stops at once, naming a route | it does not say who may call it, or an OperationID is used twice |
| `a database write must say who is acting` | an empty `domain.Actor` was passed to `InTx` |
| `cannot execute INSERT in a read-only transaction` | a change inside `db.Read`; use `db.InTx` |
| 403 for an admin | every voter abstained: check the subject's type, which must be the struct and not a pointer |
| `api/openapi.json` out of date | run `make openapi` |
| a page does not update by itself | the table is missing from `Topics`, or the query key does not start with its name |

## Removing the example

When you no longer need the tickets, delete:

```sh
git rm -r internal/tickets frontend/src/features/tickets frontend/e2e/tickets.spec.ts
git rm db/migrations/00009_tickets.sql db/queries/tickets.sql internal/store/tickets.sql.go
git rm internal/server/api/tickets.go
```

Then remove what refers to them. The compiler finds the first group for you, with
`make sqlc` and then `go vet ./...` and `make web-check`:

| Where | What |
|---|---|
| `internal/app/app.go` | the field, `tickets.New`, its settings, exports and jobs |
| `internal/server/api/api.go` | `h.ticketRoutes()` |
| `internal/cli/db_seed.go` | the sample tickets |
| `internal/cli/workflow_dump.go` | `tickets.Flow`: list your own workflow, or delete the command |
| `frontend/src/routes/index.tsx`, `components/layout/menu.ts` | the two addresses and the menu's line |
| `frontend/src/features/app/TodayPage.tsx` | the dashboard's tickets |
| `frontend/src/components/ui/Exports.tsx` | the list's name |
| `frontend/src/components/ui/SearchSelect.tsx` | it searches `/options/agents`: point it at a list of your own |

These are only words or lists, so nothing complains until you look:

| Where | What |
|---|---|
| `internal/arch_test.go` | `features`, and the examples in `TestImportRules` |
| `internal/live/live.go` | the two tables in `Topics` |
| `internal/exports/exports_test.go`, `internal/settings/settings_test.go` | the tickets cases |
| `frontend/src/features/admin/changes.ts`, `SettingsPage.tsx` | the audit log's words, and the settings area |
| `frontend/e2e/pages.spec.ts` | the menu each role sees |
| `internal/domain/roles.go`, `frontend/src/lib/roles.ts` | the `agent` role, if you have no use for it |

Deleting the migration is fine for a database you will recreate with
`make db-reset`. Once an app is live, write a new migration that drops the tables
instead.
