# overview

*In Symfony: a repository with counting queries.*

This package provides the figures on the dashboard of an administrator: the number of users, sign-ins, emails, and
jobs, and the activity of the last fourteen days.

**To add a figure:** add a query to `db/queries/overview.sql`, a field to `Overview`, and a tile to
`frontend/src/features/admin/AdminToday.tsx`.
