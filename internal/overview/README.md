# overview

*In Symfony: nothing in particular; a repository with counting queries.*

The figures on an admin's dashboard: users, sign-ins, emails and jobs, and what
was done in the last fourteen days.

**To add a figure:** a query in `db/queries/overview.sql`, a field on `Overview`,
and a tile in `frontend/src/features/admin/AdminToday.tsx`.
