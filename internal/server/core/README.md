# server/core

*In Symfony: `#[MapRequestPayload]`, `$this->json()`, and the exception listener.*

This package contains the functions shared by the handlers.

| | |
|---|---|
| `Read[T]` | reads the JSON body into a Go struct. Unknown fields are refused |
| `Actor` | returns the user, as `$this->getUser()` does |
| `WriteJSON`, `WriteProblem` | write the response |
| `Base.Fail` | converts an error into a response |

`Fail` recognises the errors in [`domain`](../../domain). Any other error is written to the log, and the user receives a
general message.
