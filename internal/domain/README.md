# domain

*In Symfony: shared classes such as roles, exceptions, and a paginator.*

This package contains types that are used by the other packages. It imports no other package from the
application, so it can be imported from any of them.

| | |
|---|---|
| `domain.go` | errors, a page of a list, IDs, and the time zone |
| `roles.go` | the roles and their hierarchy (`role_hierarchy`) |
| `actor.go` | `Actor`, which is the user, command, or job that performs an action. `IsSelf` is for a rule of "never their own" |
| `filters.go` | what narrows a list, which is read in the same way for its page and its spreadsheet |
| `tables.go` | `Table`, with which a module decides who hears of changes to its tables |
| `choice.go` | the options of a list, and the values sent by a search box |

A module reports a problem by returning one of the errors below, and the server converts the error into a
response. Thus, the modules do not depend on HTTP.

| Error | HTTP status | Shown to the user |
|---|---|---|
| `domain.FieldErrors{"title": "…"}` | 422 | a message under the field |
| `domain.Rule("…")` | 409 | the message |
| `domain.ErrForbidden` | 403 | a message that the action is not allowed |
| `domain.ErrNotFound` | 404 | a message that the record was not found |
| any other error | 500 | a general message. The error is written to the log |

**To add a role:** add it to `roles.go`, to the check on `users.roles` in a new migration, and to
`frontend/src/lib/roles.ts`.
