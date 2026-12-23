# authz

*In Symfony: voters and `denyAccessUnlessGranted()`.*

This package asks each voter whether a user may perform an action on a record.

```go
if err := t.decider.Check(actor, Assign, ticket); err != nil {
	return err // 403, or 409 with the voter's reason
}
```

A voter is a function that grants access, denies it with a reason that is shown to the user, or
abstains. Access is granted if one voter grants it, as in Symfony's *affirmative* strategy, and
it is refused if every voter abstains.

`Check` returns an error and is used to enforce a rule. `Can` returns the same answer as a
boolean, which is sent to the page so that unavailable buttons can be hidden.

Permissions are checked in two places. The route lists the roles that may call it, as
`access_control` does, and the voter then examines the record.

**To write a voter:** follow [`tickets/voter.go`](../tickets/voter.go) and pass the function to
`authz.NewDecider` in [`app`](../app). A voter uses the values passed to it, so it can be tested
without a database.
