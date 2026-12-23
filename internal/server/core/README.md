# server/core

*In Symfony: `#[MapRequestPayload]`, `$this->json()` and the exception listener.*

What every handler shares.

| | |
|---|---|
| `Read[T]` | the JSON body as a Go struct. An unknown field is refused |
| `Actor` | who is calling: `$this->getUser()` |
| `WriteJSON`, `WriteProblem` | the response |
| `Base.Fail` | the one place an error becomes a response |

`Fail` knows the errors in [`domain`](../../domain). It logs any other, and tells
the person only that something went wrong.
