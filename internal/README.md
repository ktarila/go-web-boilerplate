# internal

*In Symfony: `src/`.*

The application, one folder per subject. Go refuses to let another module import
anything under a folder named `internal`, so nothing here is a public promise.

A Symfony project groups by kind: `Controller/`, `Entity/`, `Security/Voter/`.
This one groups by subject: everything about tickets is in `tickets/`.

| | |
|---|---|
| **The app** | `app` (the container), `cli` (commands), `server` (the web), `config` |
| **Features** | `tickets` (the example), `users`, `cms` |
| **Security** | `authz` (voters), `auth` (tokens and passwords), `limit` |
| **Forms and text** | `validate`, `richtext` |
| **Background work** | `jobs`, `mail`, `notify`, `exports` |
| **Data** | `postgres`, `store` (generated), `files`, `storage`, `audit`, `settings` |
| **Shared** | `domain`, `reqctx`, `workflow`, `live`, `xlsx`, `overview`, `doctor`, `web`, `apptest` |

`arch_test.go` keeps the pieces apart, and fails the build when:

- a handler or a command goes to the SQL without passing through a module
- a feature imports one listed after it (`features`, at the top of the file)
- a general package, such as `workflow`, imports a feature
- a folder here has no README

**To add a feature:** follow [docs/new-feature.md](../docs/new-feature.md).
