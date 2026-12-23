# apptest

*In Symfony: `KernelTestCase` and its test container.*

This package starts the complete application for a test. Each test has its own database,
files are kept in memory, and emails are saved without being sent.

```go
a := apptest.New(t)
_, member := a.SignIn(…)          // after a.User("ada@example.com", domain.RoleMember)
ticket, err := a.Tickets.Open(t.Context(), member, tickets.NewTicket{…})
a.RunJobs()                       // do what a worker would
```

`a.SQL` and `apptest.One` access the database directly, for example to set a date in the past
or to count rows. The tests share no data, so they can run in parallel.

[`tickets_test.go`](../tickets/tickets_test.go) demonstrates how the package is used.
