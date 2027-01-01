# internal

*In Symfony: `src/`.*

This folder contains the application, with one folder per subject. Go does not allow other
modules to import packages from a folder named `internal`.

A Symfony project groups files by type, in folders such as `Controller/`, `Entity/`, and
`Security/Voter/`. This project groups files by subject, so the code for accounts is
in `users/`.

| | |
|---|---|
| **Application** | `app` (the container), `cli` (commands), `server` (the web server), and `config` |
| **Features** | `tickets` (the example), `users`, and `cms` |
| **Security** | `authz` (voters), `auth` (tokens and passwords), and `limit` |
| **Forms and text** | `validate` and `richtext` |
| **Background work** | `jobs`, `mail`, `notify`, and `exports` |
| **Imports** | `filereader`, for Excel, CSV, and JSON files |
| **Data** | `postgres`, `store` (generated), `files`, `storage`, `audit`, and `settings` |
| **Changing the code** | `scaffold`, for `make init`, `make feature`, `make import`, `make add-gotenberg`, and `make social-logins` |
| **Shared** | `domain`, `reqctx`, `workflow`, `live`, `metrics`, `tracing`, `xlsx`, `overview`, `doctor`, `web`, and `apptest` |

The structure is enforced by `arch_test.go`, which fails if:

- a handler or a command runs a query without calling a module
- a feature imports a feature that is listed after it in `features`, at the top of the file
- a general package, such as `workflow`, imports a feature
- a folder has no README

**To add a feature:** follow [docs/new-feature.md](../docs/new-feature.md).
