# live

*In Symfony: Mercure.*

Tells open pages that something has changed, so nobody has to reload.

1. A trigger calls `pg_notify` when a change is committed.
2. `Hub` listens, one connection for each server.
3. The browser hears "tickets changed" over `GET /api/v1/events`, a stream of
   server-sent events, and asks the API for its tickets again.

Only the name of the table and the row's id are sent, never the data. The page
fetches that through the API, where every permission applies.

**To make a table live:** give it the audit trigger ([`db`](../../db)), add it to
`Topics` with the roles that may hear of it, and start its React Query keys with
the table's name.
