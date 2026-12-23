# app

*In Symfony: `services.yaml` and the service container.*

Every module is made here, once, and given what it needs. `app.go` is the
container, written out as ordinary code:

```go
a.Tickets = tickets.New(db, authz.NewDecider(tickets.Vote), a.Notify)
```

There is no autowiring. If an argument is missing or of the wrong type, the app
does not compile, and "find usages" shows where every service comes from.

The web server, the worker and the commands all start with `app.Open`, so a rule
in a module holds for all three.

**To add a module:** add a field to `App`, make it in `OpenWith`, and give its
settings, exports and jobs to the lists below that.
