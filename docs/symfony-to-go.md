# From Symfony to Go

This guide lists common Symfony concepts, their equivalents in this project, and the main differences between them.

## Overview

| Symfony | Equivalent | |
|---|---|---|
| `bin/console`, Console commands | cobra, in `internal/cli` | [README](../internal/cli/README.md) |
| `services.yaml`, autowiring | `internal/app`, where services are created explicitly | [README](../internal/app/README.md) |
| `.env`, parameters | `.env`, `internal/config` | [README](../internal/config/README.md) |
| Controllers, `#[Route]` | `internal/server/api` | [README](../internal/server/api/README.md) |
| Kernel events | middleware | [README](../internal/server/middleware/README.md) |
| `access_control` | the `Access` of each route | [README](../internal/server/route/README.md) |
| Sessions, and a firewall with `stateless: true` | a signed token, in `internal/auth` | [README](../internal/auth/README.md) |
| Voters | each module's `voter.go` | [README](../internal/authz/README.md) |
| `is_granted()` in Twig | `<Can op="…">`, and the `can` field of a record | [README](../frontend/src/auth/README.md) |
| `role_hierarchy` | `internal/domain/roles.go` | [README](../internal/domain/README.md) |
| `switch_user` | impersonation, in `internal/users` | [README](../internal/users/README.md) |
| Validator | `internal/validate` | [README](../internal/validate/README.md) |
| Form types | a Go struct, and a React form | [guide](new-feature.md#7-the-page) |
| Doctrine ORM, repositories | SQL in `db/queries`, and sqlc | [README](../db/README.md) |
| Doctrine Migrations | goose, in `db/migrations` | [README](../db/README.md) |
| Fixtures | `make db-seed` (`internal/cli/db_seed.go`) | |
| Messenger | `internal/jobs` | [README](../internal/jobs/README.md) |
| Scheduler | `queue.Nightly` | [README](../internal/jobs/README.md) |
| Mailer | `internal/mail` | [README](../internal/mail/README.md) |
| Notifier | `internal/notify` | [README](../internal/notify/README.md) |
| Workflow | `internal/workflow` | [README](../internal/workflow/README.md) |
| RateLimiter | `internal/limit` | [README](../internal/limit/README.md) |
| HtmlSanitizer | `internal/richtext` | [README](../internal/richtext/README.md) |
| Mercure | `internal/live` | [README](../internal/live/README.md) |
| VichUploader, Flysystem | `internal/files`, `internal/storage` | [README](../internal/files/README.md) |
| Serializer's `CsvEncoder`, PhpSpreadsheet | `internal/filereader`, and a feature's `import.go` | [README](../internal/filereader/README.md) |
| GotenbergBundle, KnpSnappyBundle | `internal/pdf`, once `make add-gotenberg` has added it | [guide](new-feature.md#making-a-pdf) |
| HWIOAuthBundle, KnpUOAuth2ClientBundle | `internal/social`, once `make social-logins` has added it | [guide](new-feature.md#signing-in-with-google-or-microsoft) |
| MakerBundle, `make:crud` | `make feature` and `make import` | [guide](new-feature.md#generating-a-feature) |
| Loggable | a Postgres trigger, read by `internal/audit` | [README](../internal/audit/README.md) |
| NelmioApiDoc | `internal/server/apidoc` | [README](../internal/server/apidoc/README.md) |
| Twig, AssetMapper | React and Vite, in `frontend` | [README](../frontend/README.md) |
| Monolog | `log/slog`, from Go's standard library. A handler that sends logs elsewhere: `internal/cli/logs.go` | [README](../internal/metrics/README.md#logs) |
| PHPUnit, `KernelTestCase` | `go test`, `internal/apptest` | [README](../internal/apptest/README.md) |
| Composer | `go.mod` | |
| Compiling the container (`cache:warmup`) | the Go compiler | |
| The profiler and its toolbar | the Dev toolbar, at the bottom of each page with `make dev`: the handler, action, voter, and queries of each request, with their files and times, its permission checks, changes, jobs, notifications, and log lines, and `EXPLAIN` for a query. `--trace` for a command | [README](../internal/tracing/README.md) |
| The profiler, in short | the request log: how many queries each request made, and their time | [README](../internal/server/middleware/README.md#the-request-log) |
| An OpenTelemetry bundle | `internal/metrics` and `internal/tracing` | [README](../internal/metrics/README.md) |

## Dependency injection

Symfony reads the constructor of a service and finds its dependencies. In Go, the dependencies are passed explicitly.

```php
final class TicketService
{
    public function __construct(
        private EntityManagerInterface $em,
        private Security $security,
        private NotifierInterface $notifier,
    ) {}
}
```

```go
func New(db *postgres.DB, notifier *notify.Notifier) *Tickets {
	return &Tickets{db: db, notify: notifier, flow: Flow()}
}
```

Both examples use constructor injection. The call that Symfony's container makes automatically is written in
`internal/app/app.go`:

```go
a.Tickets = tickets.New(db, a.Notify)
```

One line is written for each service. In return, there is no container cache to clear, a missing service is reported by the
compiler, and services are created in the order in which they are written.

There is also no request scope. A PHP service usually exists for one request, while these services exist for as long as the process
and handle many requests at the same time. **Data about a request should not be stored in a field of a service.** It should be
passed as an argument.

## A request

```php
#[Route('/api/v1/tickets', methods: ['POST'])]
#[IsGranted('ROLE_MEMBER')]
public function open(#[MapRequestPayload] NewTicket $in): JsonResponse
{
    return $this->json($this->tickets->open($this->getUser(), $in));
}
```

```go
{
	Method:  post,
	Path:    "/api/v1/tickets",
	Auth:    route.AuthRequired,
	Access:  userRole,
	Handler: h.openTicket,
	Doc:     …,
},

func (h *Handlers) openTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[tickets.NewTicket](w, r); ok {
		t, err := h.App.Tickets.Open(r.Context(), core.Actor(r), in)
		h.answer(w, r, t, err)
	}
}
```

### The route table

The first line of the Go example is one entry in the route table. Symfony collects routes from attributes when the cache is built. In
this project, a route is a value. Each file in `internal/server/api` returns a list of routes, and `Routes` joins the lists. The table
is used for four purposes:

- **Startup:** the application does not start if a route does not declare who may call it.
- **The router:** every handler is wrapped in the check on roles.
- **The OpenAPI document:** the document is generated from the table, and the TypeScript types are generated from the document.
- **The pages:** a link or a button is shown to users whose roles allow the operation, as in `<Can op="openTicket">`.

There is no equivalent of `debug:router`. The routes are listed at http://localhost:8090/api/docs/.

## Kernel events and middleware

```php
#[AsEventListener]
public function onRequest(RequestEvent $event): void { /* before */ }

#[AsEventListener]
public function onResponse(ResponseEvent $event): void { /* after */ }
```

```go
func RequestLog(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now() // before
			next.ServeHTTP(w, r)
			logger.Info("request", "path", r.URL.Path, "took", time.Since(start)) // after
		})
	}
}
```

This example is shortened. The complete version is in `internal/server/middleware`.

A Symfony listener is found by its attribute and ordered by its priority. A middleware is added to the list in `server.go`, which also
determines the order.

## Exceptions and errors

Errors in Go are ordinary values. A function that can fail returns an error as its last value, and the caller handles it.

```php
$ticket = $repository->find($id) ?? throw new NotFoundHttpException();
```

```go
ticket, err := q.GetTicket(ctx, id)
if err != nil {
	return err
}
```

`if err != nil { return err }` passes the error to the caller, which is similar to an exception that is not caught. The handler converts
the error into a response, as described in the README of [domain](../internal/domain/README.md).

## Doctrine and sqlc

With Doctrine, the developer describes the objects and Doctrine generates the SQL. With sqlc, the developer writes the SQL and sqlc
generates the Go code.

```php
#[ORM\Entity(repositoryClass: TicketRepository::class)]
class Ticket { /* columns, relations, getters, setters */ }

$tickets = $repository->createQueryBuilder('t')
    ->andWhere('t.author = :author')
    ->setParameter('author', $user)
    ->orderBy('t.updatedAt', 'DESC')
    ->getQuery()->getResult();
```

```sql
-- name: ListStaleTickets :many
SELECT id FROM tickets WHERE place = 'answered' AND updated_at < @before ORDER BY updated_at LIMIT 500;
```

```go
ids, err := q.ListStaleTickets(ctx, time.Now().AddDate(0, 0, -7))
```

| Doctrine | sqlc |
|---|---|
| change the entity, then run `make:migration` | write the migration |
| `$em->persist($t); $em->flush();` | `q.InsertTicket(ctx, …)`, which runs immediately |
| `$em->wrapInTransaction(…)` | `db.InTx(ctx, actor, …)` |
| `$ticket->getAuthor()->getName()`, which runs a second query | `JOIN users`, in the same query |
| `$em->lock($t, LockMode::PESSIMISTIC_WRITE)` | `SELECT … FOR UPDATE` |
| `Paginator`, which runs a second query for the total | `count(*) OVER ()` |
| lifecycle callbacks | Go code, or a trigger |
| identity map, lazy loading, and proxies | no equivalent |

Optional filters require more care in SQL (`ListTickets` is an example), and a new column has to be added to the `INSERT` query. However,
the query in the file is the query that is executed, lazy loading cannot cause additional queries in a loop, and sqlc reports columns that
do not exist.

## Voters

```php
protected function voteOnAttribute(string $attribute, mixed $ticket, TokenInterface $token): bool
{
    $admin = $this->decisionManager->decide($token, ['ROLE_ADMIN']);

    return match ($attribute) {
        'ticket.view'  => $admin || $ticket->getAuthor() === $token->getUser(),
        'ticket.close' => $admin,
    };
}
```

```go
switch action {
case View, Reopen:
	return authz.Grant
…
```

There is no `supports()`. A voter is written for one type of record, so a record of another type is reported by the compiler, and an
action that the voter does not know is refused. A refusal can include a reason, which is shown to the user. The complete voter is in [`tickets/voter.go`](../internal/tickets/voter.go).

### `is_granted()` in templates

```twig
{% if is_granted('ROLE_ADMIN') %} … {% endif %}
{% if is_granted('ticket.reply', ticket) %} … {% endif %}
```

```tsx
<Can op="impersonate">…</Can>
{t.can.reply && <ReplyForm ticket={t} />}
```

React runs in the browser and cannot call a voter, so the server sends the answers:

- **Roles.** `Abilities` in `internal/server/api/api.go` goes through the route table and collects the operations that the roles of the user
  allow. The list is returned by `/api/v1/me`, and `<Can>` looks for the operation in it.
- **Records.** The module asks the voter with `may.Can` when it loads a record, and returns the answers in the `can` field. An answer that a
  page needs has to be added to this field in Go.

## Validation

```php
class NewTicket
{
    #[Assert\NotBlank]
    #[Assert\Length(max: 120)]
    public string $title;
}
```

```go
v := validate.New()
v.Text("title", &in.Title, validate.Required, validate.Max(120))
if err := v.Err(); err != nil {
	return Ticket{}, err
}
```

The validator is not run automatically. It is called by the module, so the rules also apply to commands and jobs, which do not use
`#[MapRequestPayload]`.

## Messenger

```php
$this->em->persist($ticket);
$this->em->flush();
$this->bus->dispatch(new AnnounceTicket($ticket->getId()));
```

```go
err := t.db.InTx(ctx, actor, func(q *store.Queries) error {
	if err := q.InsertTicket(ctx, …); err != nil {
		return err
	}
	_, err := jobs.Enqueue(ctx, q, AnnounceJob, announcement{TicketID: id})
	return err
})
```

In the PHP example, a crash between the last two lines results in a ticket that is not announced. In the Go example, the ticket and the job are
saved together. Symfony can provide the same guarantee when the Doctrine transport uses the same connection and the message is dispatched
inside the transaction, or with an outbox.

The worker is part of the same program. `app serve` runs a worker with the web server, and `app worker` runs one separately.

## Differences in Go

- **Packages.** Each folder is a package. Names that start with a capital letter can be used by other packages, and other names are private to the
  folder.
- **Structs.** Go has no classes or inheritance. A struct has fields, and methods can be defined on it.
- **Interfaces.** Interfaces are usually small, and are defined by the code that uses them. An interface is not needed for each service, as the struct
  can be passed directly.
- **Imports.** Two packages cannot import each other, which is why `features` in `internal/arch_test.go` has an order.
- **Null values.** A string cannot be `nil`, and its empty value is `""`. A column that may be null is a pointer, such as `*string`.
- **Unused code.** Unused imports and local variables are compile errors. The majority of editors can remove unused imports automatically.
- **Reloading.** Go code is compiled, so `make dev` rebuilds and restarts the server when a file is saved, which takes a few seconds.
