# live

*In Symfony: Mercure.*

This package notifies open pages of changes, so that the data on a page is updated without reloading it.

1. A trigger calls `pg_notify` when a change is committed.
2. `Hub` receives the notification. Each server has one connection for this purpose.
3. The browser receives the name of the table over `GET /api/v1/events`, as Server-Sent Events, and requests
   the data from the API again.

The notification contains the name of the table and the ID of the row, without the data. The data is requested
through the API, where the permissions are checked.

`Count` is the number of open pages, for the [metrics](../metrics/README.md).

**To add live updates to a table:** add the audit trigger to the table ([`db`](../../db)), add the table to
the `Tables` of its module with who may be notified, and use the name of the table as the first part of its React Query
keys.
