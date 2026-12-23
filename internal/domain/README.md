# domain

*In Symfony: the small shared classes: roles, exceptions, a paginator.*

Words every other package uses. It imports nothing of ours, so anything may
import it.

| | |
|---|---|
| `domain.go` | the errors, a page of a list, ids, the time zone |
| `roles.go` | the roles, and which include which (`role_hierarchy`) |
| `actor.go` | `Actor`: who is acting, whether a person, a command or a job |
| `search.go` | what a search box sends |

An error here is an answer. A module returns one, and the server turns it into a
response, so no module knows about HTTP:

| Return | HTTP | What the person sees |
|---|---|---|
| `domain.FieldErrors{"title": "…"}` | 422 | a message under the field |
| `domain.Rule("…")` | 409 | the message |
| `domain.ErrForbidden` | 403 | not allowed |
| `domain.ErrNotFound` | 404 | not found |
| anything else | 500 | an apology; the error itself goes to the log |

**To add a role:** `roles.go`, the check on `users.roles` in a new migration, and
`frontend/src/lib/roles.ts`.
