# metrics

*In Symfony: an OpenTelemetry bundle.*

This package counts and times what the application does, and sends the numbers to a monitoring service once a minute. It
uses OTLP, the protocol of [OpenTelemetry](https://opentelemetry.io), which most services accept. Nothing else has to be
installed, and another service can be used without changing the code.

The [logs](#logs) and the [traces](../tracing/README.md) go to the same service. Nothing is measured or sent until these are set, in `.env` or in the environment:

```
OTEL_EXPORTER_OTLP_ENDPOINT=https://otlp-gateway-prod-us-east-0.grafana.net/otlp
OTEL_EXPORTER_OTLP_HEADERS="Authorization=Basic …"
OTEL_SERVICE_NAME=shop
```

The service gives the first two. In Grafana Cloud, which has a free plan, they are on the OpenTelemetry tile of the
stack. The header is a secret. The service has to accept OTLP over HTTP, as gRPC is not included.

The library reads the [other standard variables](https://opentelemetry.io/docs/specs/otel/protocol/exporter/) too. For
example, `OTEL_METRIC_EXPORT_INTERVAL=10000` sends every ten seconds, which is useful when trying it.

If the service cannot be reached, the application continues, and writes `logs, metrics or traces not sent` to its own log, with the
reason. `app logs:test` sends one line, and reports whether the service accepted it.

## What is measured

| Metric | Attributes | |
|---|---|---|
| `http.server.request.duration` | `http.route`, `http.request.method`, `http.response.status_code` | requests, except for streams |
| `db.client.operation.duration` | `db.query.summary`, and `error.type` if it failed | queries, by their name in `db/queries`. `other` includes `BEGIN` and `COMMIT` |
| `app.db.connections.in_use`, `.max`, `.wait` | | the connection pool, and the time spent waiting for a free connection |
| `app.job.duration` | `kind`, `result` | each try at a job: `succeeded`, `retrying`, or `failed` for the last time |
| `app.emails` | `result` | emails `sent`, or `refused` by the mail server |
| `app.queue.due`, `app.queue.oldest_due` | `queue` | `jobs` and `emails` that could be done now, and how long the oldest has waited |
| `app.live.streams` | | open pages that listen for [live updates](../live) |

A duration also gives the number of times it was recorded, so requests and errors are counted by the first metric.

The queues are in the database, so every process sends the same numbers for them. Use `max`, not `sum`.

Grafana writes the names in the Prometheus style. Some useful queries:

```
# The share of requests that fail
sum(rate(http_server_request_duration_seconds_count{http_response_status_code=~"5.."}[5m]))
  / sum(rate(http_server_request_duration_seconds_count[5m]))

# The time within which 95% of the requests to each route are answered
histogram_quantile(0.95, sum by (le, http_route) (rate(http_server_request_duration_seconds_bucket[5m])))

# The worker has stopped, or cannot keep up
max by (queue) (app_queue_oldest_due_seconds) > 300
```

## Logs

`app serve` and `app worker` also send each line of their log, which is still written to stderr. This is done by
`internal/cli/logs.go`. A line has its level and its fields, such as `request_id`, and the same `service.name` and
`service.instance.id` as the metrics. The lines written with `--verbose` are only sent with that option.

In Grafana, they are under Explore, in the Loki source: `{service_name="shop"}`.

A log line may contain the address of a request, and the text of an error. **Personal details should not be logged**, as the
service keeps a copy of them. An error that stops the application from starting may only be on stderr.

## Adding a metric

A new feature needs nothing: its routes, queries, and jobs are measured already.

**To add a metric:** add it to `metrics.go`, with a method that records it. The module does not import this package.
It accepts a function, as `OnDone` in [`jobs`](../jobs) does, and `Measure` in `internal/app/metrics.go` connects the two.

**An attribute may only have a few known values.** An ID, a path, an email address, or the text of an error must not be used.
Services charge for each combination of values, and a value could be a personal detail.
