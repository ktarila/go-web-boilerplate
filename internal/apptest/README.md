# apptest

*In Symfony: `KernelTestCase`, and its test container.*

Starts the whole app for a test: a database of its own, files kept in memory,
email that goes nowhere.

```go
a := apptest.New(t)
_, member := a.SignIn(…)          // after a.User("ada@example.com", domain.RoleMember)
ticket, err := a.Tickets.Open(t.Context(), member, tickets.NewTicket{…})
a.RunJobs()                       // do what a worker would
```

`a.SQL` and `apptest.One` look behind the app's back, to set a date in the past
or to count rows. Tests run side by side, because they share nothing.

See [`tickets_test.go`](../tickets/tickets_test.go) for all of it in use.
