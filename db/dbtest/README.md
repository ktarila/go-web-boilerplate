# db/dbtest

*In Symfony: DAMADoctrineTestBundle.*

`dbtest.New(t)` gives a test an empty, migrated database, and drops it when the
test ends.

The migrations run once, into a template database, and Postgres copies that for
each test. A test therefore commits as the real app does, and tests run side by
side. Symfony's usual answer, one shared database and a transaction rolled back
after each test, allows neither.

Most tests want [`internal/apptest`](../../internal/apptest), which calls this
and starts the whole app on the result. Without `APP_TEST_DATABASE_URL` these
tests are skipped, so use `make test-db`.
