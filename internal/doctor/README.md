# doctor

*In Symfony: `about`, `debug:*` and LiipMonitorBundle.*

Checks everything the app depends on: the database, its migrations, file storage
and the mail server. It is what `make doctor`, the admin's Connections page and
the container's health check run.

**To check something else:** add it to `Check`, with a message that says what to
do about it.
