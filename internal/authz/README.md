# authz

*In Symfony: voters and `denyAccessUnlessGranted()`.*

This package asks a voter whether a user may perform an action on a record.

```go
if err := may.Check(ctx, actor, Deactivate, user); err != nil {
	return err // 403, or 409 with the voter's reason
}
```

A voter is a function that grants access, or denies it with a reason that is shown to the user. Each
module has one, for one type of record, so there is no `supports()`: a record of another type does not
compile, and an action that the voter does not know is denied.

`Check` returns an error and is used to enforce a rule. `Can` returns the same answer as a
boolean, which is sent to the page so that unavailable buttons can be hidden. The answers of `Check` are in the
[trace](../tracing/README.md) of the request.

Permissions are checked in two places. The route lists the roles that may call it, as
`access_control` does, and the voter then examines the record.

**To write a voter:** follow [`users/voter.go`](../users/voter.go), which passes the function to
`authz.NewVoter`. A voter uses the values passed to it, so it can be tested
without a database.
