# audit

*In Symfony: Loggable (Gedmo or DoctrineExtensions).*

Reads the audit log: who changed what, when, from where, and what it said before.

The log is written by a Postgres trigger, not by Go, so it also catches a change
made from a command, a job or `psql`. `postgres.InTx` tells the trigger who is
acting.

| | |
|---|---|
| `audit.go` | `Note`, for an event that changes no row, such as a download |
| `actions.go` | `Search`, for the admin page and `audit:search` |

**To audit a table:** add the trigger to its migration ([`db`](../../db)).
