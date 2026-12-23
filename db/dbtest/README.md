# db/dbtest

*In Symfony: DAMADoctrineTestBundle.*

`dbtest.New(t)` creates an empty, migrated database for a test and removes it when the test
ends.

The migrations are run once on a template database, which Postgres copies for each test. As
the tests do not share a database, they can commit transactions and run in parallel. The
usual approach in Symfony, in which tests share a database and each transaction is rolled
back, does not allow either.

The majority of tests should use [`internal/apptest`](../../internal/apptest), which calls
this package and starts the complete application. These tests are skipped if
`APP_TEST_DATABASE_URL` is not set, so they should be run with `make test-db`.
