# doctor

*In Symfony: `about`, `debug:*`, and LiipMonitorBundle.*

This package checks the services that the application depends on: the database and its migrations, file
storage, and the mail server. It is used by `make doctor`, the Connections page, and the health check of
the container.

**To add a check:** add it to `Check`, with a message that explains how to correct the problem.
