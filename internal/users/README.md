# users

*In Symfony: the Security component, `UserProvider` and `switch_user`.*

People: accounts, roles, signing in and sessions.

| | |
|---|---|
| `actions.go` | everything that can be done: add, sign in, change roles, impersonate … |
| `users.go` | the types, and the checks the actions share |
| `session.go` | opening a session, and how long one lasts |
| `password.go` | the emails with a link to set a password |
| `voter.go` | who may do what to an account |
| `export.go` | the list as a spreadsheet |

There is no public sign-up: an admin adds someone, who is emailed a link to set a
password. To add sign-up, write an action that calls `Add` as `domain.Visitor`
with the member role, and a public route for it.

**Impersonation** is `switch_user`. An admin sees the app as someone else, with a
bar across the top saying so, and the audit log keeps both names.

`make db-seed` adds one person per role. `make admin EMAIL=…` makes a real one.
