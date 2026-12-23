# auth

*In Symfony: the password hashers and token handlers of the Security component.*

This package signs and verifies tokens and hashes passwords. It has no information about
users, which are managed by [`users`](../users).

| | |
|---|---|
| `token.go` | the access token, which is a signed JWT that lasts for 15 minutes |
| `secret.go` | password hashes (bcrypt), the rules for a new password, and random secrets |

**Tokens are used instead of sessions in memory.** Any instance can verify a token, so several
instances can run behind a load balancer without sticky sessions, and an instance can be
replaced without signing users out. The instances must have the same `APP_SECRET` and use the
same database.

The browser has two tokens. The access token is kept in memory and sent with each request. The
refresh token is stored in an `HttpOnly` cookie and is exchanged for a new access token, and a
new refresh token, when the access token expires.

The access token contains the ID of the sign-in. The user and the user's roles are read from
Postgres for each request, with one query. Thus, signing out, deactivating an account, or
changing its roles takes effect immediately. This query can be avoided by storing the user and
roles in the token (in `Issue`, and in `Authenticate` in [`users`](../users)). However, such a
change could then take up to 15 minutes to apply.
