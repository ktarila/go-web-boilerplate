# Go web boilerplate

Go doesn't need a web framework, but every project needs a structure. This is a starting point with that structure
decided and the features most web applications need already built. Clone it once, and forget where it came from: the
code is yours to change, and there is nothing to upgrade. If you fix something every new project would want, a pull
request is welcome.

This is a web application that can be cloned and extended, for Symfony developers who want to write Go.
It includes accounts, roles, background jobs, email, a website editor, and one example feature. Every folder
has a README that states what the folder does and what it is called in Symfony.

The application is one binary that uses Go, Postgres, and React. It does not use a web framework. Requests are
handled by the router in Go's standard library, the SQL is written by hand and compiled with
[sqlc](https://sqlc.dev), and the commands use [cobra](https://cobra.dev).

## Start

Go 1.27, Node 24, Docker, and make are required. The other tools are downloaded at fixed versions for this
project and are not installed on the system.

```sh
make init MODULE=github.com/you/shop NAME="Shop" PRESET=cms   # once, to make the clone yours
make dev                                                      # everything, reloading as you save
make db-seed                                                  # in another terminal: sample users
```

The preset determines what the project starts with:

| Preset | Contents | Suitable for |
|---|---|---|
| `standard` | accounts, roles, jobs, email, notifications, exports, files, and settings. `/` leads to the app or to signing in | an internal application |
| `cms` | the same, and a public website with its editor | an application with a public website |
| `full` | the same as `cms`, and the example feature, which is a support desk. This is the default | exploring the code |

`make init` also replaces the history of the clone with a single commit and removes the remote. It leaves git
alone if no remote is this boilerplate, or if the clone has commits that no remote has.

`DRY_RUN=1` shows what would change and does not write to the project. With `standard` or `cms`, the changes in the
clone have to be committed first.

The application is available at http://localhost:5190. The sample users have the password `sample-password`:

| User | Access |
|---|---|
| `admin@example.com` | all pages, including users, settings, jobs, the website, and everyone's tickets |
| `user@example.com` | opening tickets |

| Address | Contents |
|---|---|
| http://localhost:5190 | the application |
| http://localhost:8090/api/docs/ | the API documentation |
| http://localhost:8040 | emails sent during development |

The **Dev toolbar**, at the bottom of each page, is like the toolbar of Symfony's profiler. It lists the requests that the page made and,
for each, the methods, files, queries, times, permission checks, changes, jobs, notifications, and log lines. It also explains a query, and says whether an index fits ([`internal/tracing`](internal/tracing/README.md)). For a command, add
`--trace`. It exists only with `make dev`.

The complete application can also be run in containers with `make docker-up`. It is then available at
http://localhost:8090.

## Structure

```
cmd/app/        the program: one binary for the server, the worker, and the commands
internal/       the application, with one folder per subject
  app/          the "container", where every module is created
  tickets/      the example feature, and a suitable place to start reading
  server/       routes, handlers, and middleware
  jobs/         background jobs
db/             migrations and queries, in SQL
frontend/       the React app
scripts/        make backup and make restore
deploy/         Docker compose files, and the scripts for a server of your own
docs/           the guides listed below
AGENTS.md       the architecture and conventions, for AI assistants
```

- **[From Symfony to Go](docs/symfony-to-go.md)** lists Symfony concepts and their equivalents in this project.
- **[Build a feature](docs/new-feature.md)** describes how to build a feature, from the table to the page, and
  how to remove the example. It also covers importing a file and making a PDF.
- **[internal/](internal/README.md)** lists the packages.
- **[AGENTS.md](AGENTS.md)** explains the architecture to AI assistants. `CLAUDE.md` imports it for Claude Code, so
  changes should be made in `AGENTS.md`.

## Commands

All the commands are listed by `make`. The following are used frequently:

| Command | Purpose |
|---|---|
| `make dev` | runs the application and reloads it when a file is saved |
| `make feature NAME=orders` | writes a new feature, after asking who may do what |
| `make import NAME=orders` | writes an import of an Excel, CSV, or JSON file into a feature, after asking for its fields |
| `make add-gotenberg` | adds PDFs made from HTML, with the Gotenberg service |
| `make social-logins` | adds signing in with Google and Microsoft, which an administrator sets up |
| `make migration NAME=add_orders` | creates a migration |
| `make sqlc` | generates Go code from the SQL. `make dev` also does this when a file is saved |
| `make openapi` | generates the types of the React app from the Go routes |
| `make check` | runs the lint, tests, and build. CI runs this and `make e2e` |
| `make e2e` | runs the browser tests |
| `make vuln` | checks the Go code for known vulnerabilities. CI also runs this, on each push and every week |
| `make backup` | writes the local database and files to a zip in `backups/` |
| `make restore BACKUP=backups/….zip` | replaces the local database with the one in the zip, and adds its files |
| `make admin EMAIL=you@example.com` | creates an administrator |
| `go run ./cmd/app` | lists the commands of the application, as `bin/console` does |

### Generating code

Four of the commands write code that most applications need. Each asks for what it needs to know, if anything, shows the
changes, and writes them only after confirmation. The result is ordinary code that belongs to the project.

- **`make feature`** writes a list, a form that adds and edits, files on a record, the rules for who may do what, and tests.
  [Guide](docs/new-feature.md#generating-a-feature)
- **`make import`** writes `import.go` in a feature: a struct for a row, its validation, and an action that reads the file.
  The action logs each row until it is changed to save them. [Guide](docs/new-feature.md#importing-a-file)
- **`make add-gotenberg`** adds a Docker service of about 1 GB that prints PDFs, and `internal/pdf`, which has a base template
  and accepts HTML. [Guide](docs/new-feature.md#making-a-pdf)
- **`make social-logins`** adds signing in with Google and Microsoft, and a page on which an administrator turns each one on.
  Their secrets are encrypted in the database. [Guide](docs/new-feature.md#signing-in-with-google-or-microsoft)

## Deployment

`make build` creates one file, `bin/app`, which contains the React app and the migrations. The `Dockerfile`
creates an image of about the same size. The application requires the variables in `.env.example`, with
`APP_ENV=prod`, an https address, and a new secret. It is started with `app serve --migrate`.

**On a server of your own**, with Ubuntu or Debian, two commands do the work: `make server-setup` installs PostgreSQL, nginx,
a certificate, and nightly backups, and `make deploy` puts a version live. [`deploy/server`](deploy/server/README.md) explains
each step. The scripts are optional, and the folder can be deleted.

Several instances can run behind a load balancer, as users are identified by a signed token and sessions are not
kept in the memory of an instance. However, each instance keeps its own count of sign-in attempts
([`internal/limit`](internal/limit/README.md)).

To send its logs, metrics, and traces to a monitoring service, set `OTEL_EXPORTER_OTLP_ENDPOINT` and `OTEL_EXPORTER_OTLP_HEADERS` to the values given by Grafana Cloud, or
by any other service that accepts OTLP. Nothing is sent without them ([`internal/metrics`](internal/metrics/README.md), [`internal/tracing`](internal/tracing/README.md)).

`make backup` and `make restore` are for development, and refuse to run on other than the local services. Without
`deploy/server`, backups of Postgres and of the storage bucket in production have to be arranged separately, and restoring them
should be tested.

## Licence

The boilerplate is available under the [MIT licence](LICENSE), so it can be used, modified, and redistributed, including
in commercial applications. The copyright notice has to be kept in copies of the code. Swagger UI, in
`internal/server/swagger`, has [its own licence](internal/server/swagger/LICENSE).
