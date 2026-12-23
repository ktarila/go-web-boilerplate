# From Symfony to Go

Where each thing you know lives in this project, and what is different about it.

## The map

| Symfony | Here | |
|---|---|---|
| `bin/console`, Console commands | cobra, in `internal/cli` | [README](../internal/cli/README.md) |
| `services.yaml`, autowiring | `internal/app`, written by hand | [README](../internal/app/README.md) |
| `.env`, parameters | `.env`, `internal/config` | [README](../internal/config/README.md) |
| Controllers, `#[Route]` | `internal/server/api` | [README](../internal/server/api/README.md) |
| Kernel events | middleware | [README](../internal/server/middleware/README.md) |
| `access_control` | each route's `Access` | [README](../internal/server/route/README.md) |
| The session, the firewall's `stateless: true` | a signed token, in `internal/auth` | [README](../internal/auth/README.md) |
| Voters | each module's `voter.go` | [README](../internal/authz/README.md) |
| `role_hierarchy` | `internal/domain/roles.go` | [README](../internal/domain/README.md) |
| `switch_user` | impersonation, in `internal/users` | [README](../internal/users/README.md) |
| Validator | `internal/validate` | [README](../internal/validate/README.md) |
| Form types | a Go struct, and a React form | [README](../internal/tickets/README.md) |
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
| Loggable | a Postgres trigger, read by `internal/audit` | [README](../internal/audit/README.md) |
| NelmioApiDoc | `internal/server/apidoc` | [README](../internal/server/apidoc/README.md) |
| Twig, AssetMapper | React and Vite, in `frontend` | [README](../frontend/README.md) |
| Monolog | `log/slog`, from Go's own library | |
| PHPUnit, `KernelTestCase` | `go test`, `internal/apptest` | [README](../internal/apptest/README.md) |
| Composer | `go.mod` | |
| the `var/cache` warm-up | the compiler | |
| the profiler | none: read the log, and `make psql` | |

## Dependency injection

Symfony reads your constructor and finds the services. In Go you pass them.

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
func New(db *postgres.DB, decider *authz.Decider, notifier *notify.Notifier) *Tickets {
	return &Tickets{db: db, decider: decider, notify: notifier, flow: Flow(decider)}
}
```

It is the same idea, constructor injection, without the container. The call that a
container would make for you is in `internal/app/app.go`:

```go
a.Tickets = tickets.New(db, authz.NewDecider(tickets.Vote), a.Notify)
```

You write one line for each service. In return there is no cache to clear, a
missing service is a compile error, and the order things start in is the order you
read.

There is also no request scope. A PHP service lives for one request; these live as
long as the process, and serve many requests at the same moment. **Never keep
something about one request in a field.** Pass it as an argument.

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
{Method: post, Path: "/api/v1/tickets", Auth: route.AuthRequired, Access: members, Handler: h.openTicket, Doc: …},

func (h *Handlers) openTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[tickets.NewTicket](w, r); ok {
		t, err := h.App.Tickets.Open(r.Context(), core.Actor(r), in)
		h.answer(w, r, t, err)
	}
}
```

### The route table

That first line is one entry in the route table. Symfony collects its routes from
attributes when it builds the cache. Here a route is a value, each file in
`internal/server/api` returns a list of them, and `Routes` joins the lists. Four
things read the table:

- **startup**, which refuses a route that does not say who may call it
- **the router**, which wraps every handler in the check on roles
- **the OpenAPI document**, and from it the TypeScript types
- **the page**, which shows a link or a button only to those whose roles allow the
  call: `<Can op="openTicket">`

There is no `debug:router`. The list is at http://localhost:8090/api/docs/.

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

(Shortened. The real one is in `internal/server/middleware`.)

A listener is found by its attribute and placed by its priority. A middleware is
placed by hand, in the list in `server.go`.

## Exceptions and errors

Go has no exceptions. A function that can fail returns an error as its last value,
and you decide there and then.

```php
$ticket = $repository->find($id) ?? throw new NotFoundHttpException();
```

```go
ticket, err := q.GetTicket(ctx, id)
if err != nil {
	return err
}
```

`if err != nil { return err }` is what an exception does for you out of sight. The
handler at the top turns the error into a response: see the table in
[domain](../internal/domain/README.md).

## Doctrine and sqlc

With Doctrine you describe objects, and it writes the SQL. With sqlc you write the
SQL, and it writes the objects.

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
| change the entity, run `make:migration` | write the migration |
| `$em->persist($t); $em->flush();` | `q.InsertTicket(ctx, …)`, which runs now |
| `$em->wrapInTransaction(…)` | `db.InTx(ctx, actor, …)` |
| `$ticket->getAuthor()->getName()`, a second query | `JOIN users`, in the one query |
| `$em->lock($t, LockMode::PESSIMISTIC_WRITE)` | `SELECT … FOR UPDATE` |
| `Paginator`, a second query for the total | `count(*) OVER ()` |
| lifecycle callbacks | a line of Go, or a trigger |
| identity map, lazy loading, proxies | none |

What you lose: a filter that is only sometimes there takes a little care in SQL
(see `ListTickets`), and a new column means touching the `INSERT`. What you gain:
the query you read is the query that runs, there are no surprise queries in a
loop, and sqlc refuses a column that does not exist.

## Voters

```php
protected function voteOnAttribute(string $attribute, mixed $ticket, TokenInterface $token): bool
{
    $agent = $this->decisionManager->decide($token, ['ROLE_AGENT']);

    return match ($attribute) {
        'ticket.view'  => $agent || $ticket->getAuthor() === $token->getUser(),
        'ticket.close' => $agent,
    };
}
```

```go
switch action {
case View, Reopen:
	return authz.Grant
…
```

`supports()` is the check at the top that returns `authz.Abstain`. A refusal can
carry a reason, which the person sees. The whole voter is
[`tickets/voter.go`](../internal/tickets/voter.go).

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

Nothing runs it for you. The module calls it, so the rules also hold for commands
and jobs, where `#[MapRequestPayload]` never looks.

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

In the PHP above, a crash between the last two lines leaves a ticket that nobody
hears of. Here the ticket and the job are saved together. Symfony can do the same
with the Doctrine transport and `DispatchAfterCurrentBusStamp`, or an outbox.

The worker is part of the same program: `app serve` runs one, or run `app worker`
on its own.

## Go habits that will surprise you

- **A folder is a package**, and the package is the unit of privacy. A name with a
  capital letter is public; any other is private to its folder.
- **No classes.** A struct has fields, and functions can be attached to it. There is
  no inheritance.
- **Interfaces are small, and belong to the user of the thing.** You do not write an
  interface for each service. You pass the struct.
- **Two packages cannot import each other.** This is why `features` in
  `internal/arch_test.go` has an order.
- **`nil` is not `null` everywhere.** A string cannot be nil; its empty value is `""`.
  A column that may be null arrives as a pointer: `*string`.
- **Unused imports and variables do not compile.** Your editor removes them.
- **`make dev` restarts the server when you save**, because the code is compiled. It
  takes a few seconds.
