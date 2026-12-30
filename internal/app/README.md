# app

*In Symfony: `services.yaml` and the service container.*

Each module is created here, once, and is given its dependencies. `app.go` has the role of
the container and is written as ordinary code:

```go
a.Users = users.New(users.Deps{DB: db, Logger: logger, …})
```

There is no autowiring. If an argument is missing or has the wrong type, the compiler
reports an error, and an editor can show where each service is created.

The web server, the worker, and the commands start with `app.Open`, so the rules in a module
apply to all three.

`metrics.go` connects the shared modules to the [metrics](../metrics/README.md).

**To add a module:** add a field to `App`, create the module in `OpenWith`, and add its
settings, exports, and jobs to the lists that follow, its tables to `Tables`, and its workflow to `Workflows`.
A test compares `Tables` with the triggers in the database, so that a table is not forgotten.
