# authz

*In Symfony: voters, and `denyAccessUnlessGranted()`.*

Asks "may this person do this to that record?" of every voter.

```go
if err := t.decider.Check(actor, Assign, ticket); err != nil {
	return err // 403, or 409 with the voter's reason
}
```

A voter is one function, which grants, denies with a reason meant for the
person, or abstains. One grant is enough (Symfony's *affirmative* strategy). If
every voter abstains the answer is no.

`Check` is for enforcing. `Can` gives the same answer as a yes or no, and is sent
to the page so that it can leave a button out.

There are two gates. The **route** says which roles may call it at all, as
`access_control` does. The **voter** then looks at the record.

**To write a voter:** copy [`tickets/voter.go`](../tickets/voter.go), and pass it
to `authz.NewDecider` in [`app`](../app). It only looks at what it is given, so
its test needs no database.
