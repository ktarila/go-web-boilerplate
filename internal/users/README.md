# users

*In Symfony: the Security component, `UserProvider`, and `switch_user`.*

This package manages accounts, roles, signing in, and sessions.

| | |
|---|---|
| `actions.go` | the actions, such as adding a user, signing in, changing roles, and impersonating |
| `users.go` | the types, and the validation shared by the actions |
| `session.go` | starting a session, and the time that a session lasts |
| `password.go` | the emails that contain a link to set a password |
| `voter.go` | the permissions for an account |
| `export.go` | the list as a spreadsheet |

Public registration is not included. An administrator adds a user, who receives an email with a link to set a password.
Registration can be added with an action that calls `Add` as `domain.Visitor` with the member role, and a public route.

**Impersonation** is the equivalent of `switch_user`. The administrator sees the application as another user, a bar at the top
of the page states this, and the audit log records both names.

`make db-seed` adds one sample user for each role, and `make admin EMAIL=…` creates an administrator.
