# Go web boilerplate

A web application to clone and build on, for a Symfony developer who wants to
write Go. It has accounts, roles, background jobs, email, a website editor and one
example feature, and every folder has a README that says what it does and what it
is called in Symfony.

Go, Postgres and React, in one binary. No framework: the standard library's
router, SQL you write yourself ([sqlc](https://sqlc.dev)), and
[cobra](https://cobra.dev) for commands.

## Start

You need Go 1.27, Node 24, Docker and make. Nothing else is installed on your
machine: the other tools are fetched at a fixed version, for this project only.

```sh
make init MODULE=github.com/you/shop NAME="Shop"   # once, to make the clone yours
make dev                                           # everything, reloading as you save
make db-seed                                       # in another terminal: sample users
```

Open http://localhost:5190 and sign in. Each has the password `sample-password`:

| | |
|---|---|
| `admin@example.com` | everything, including users, settings and jobs |
| `editor@example.com` | the website |
| `agent@example.com` | answers tickets |
| `member@example.com` | opens tickets |

| | |
|---|---|
| http://localhost:5190 | the app |
| http://localhost:8090/api/docs/ | the API |
| http://localhost:8040 | emails sent in development |

To run the whole app in containers instead: `make docker-up`, then
http://localhost:8090.

## Where things are

```
cmd/app/        the program: one binary for the server, the worker and commands
internal/       the application, one folder per subject
  app/          the "container": every module is made here
  tickets/      the example feature. Read this first
  server/       routes, handlers and middleware
  jobs/         background work
db/             migrations and queries, in SQL
frontend/       the React app
deploy/         Docker compose files
docs/           the guides below
```

- **[From Symfony to Go](docs/symfony-to-go.md):** where each thing you know lives
- **[Build a feature](docs/new-feature.md):** from the table to the page, step by
  step, and how to remove the example
- **[internal/](internal/README.md):** every package

## Commands

`make` lists them all. The ones you will use:

| | |
|---|---|
| `make dev` | run it, with live reload |
| `make migration NAME=add_orders` | start a migration |
| `make sqlc` | Go code from your SQL (`make dev` does it as you save) |
| `make openapi` | the React app's types, from the Go routes |
| `make check` | everything CI runs |
| `make e2e` | browser tests |
| `make admin EMAIL=you@example.com` | a real admin account |
| `go run ./cmd/app` | the app's own commands, like `bin/console` |

## Going live

`make build` makes one file, `bin/app`, with the React app and the migrations
inside; the `Dockerfile` makes an image of about the same size. Give it the
variables in `.env.example`, with `APP_ENV=prod`, an https address and a secret of
your own, and run `app serve --migrate`.

Run as many instances as you like, behind a load balancer: people carry a signed
token, and nothing about them is kept in a server's memory. The one thing each
instance counts for itself is failed sign-ins (`internal/limit`).

You still have to arrange a backup of Postgres and of the bucket, and to try
restoring one.
