# auth

*In Symfony: the Security component's hashers and token handlers.*

How signing in works, without knowing what a user is: [`users`](../users) does.

| | |
|---|---|
| `token.go` | the access token: a signed JWT, good for 15 minutes |
| `secret.go` | password hashes (bcrypt), the rules for a new password, and random secrets |

**Tokens, not server-side sessions in memory.** Any instance can check a token, so
you can run several behind a load balancer, with no sticky sessions, and replace
one without signing anybody out. They need the same `APP_SECRET` and the same
database.

A browser holds two things. The access token is kept in memory and sent with
every call. The refresh cookie is `HttpOnly`, lasts longer, and is exchanged for
a new token, and a new cookie, when the old one runs out.

The token names a sign-in and nothing else. Who the person is, and their roles,
are read from Postgres on every request, in one query. That is why signing out,
deactivating someone or changing their roles takes effect at once. To do without
that query, put the user and roles in the token (`Issue`, and `Authenticate` in
[`users`](../users)), and accept that such a change can take up to 15 minutes.
