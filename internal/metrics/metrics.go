// Package metrics counts and times what the app does, and sends the numbers to a
// monitoring service of your choice. It speaks OTLP, OpenTelemetry's protocol,
// which most of them accept, so changing service is a change of configuration.
//
// An attribute holds one of a few known values. Never put an id, a path, an
// address or the text of an error in one: services charge for each new value, and
// it may be somebody's personal details.
package metrics

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	sdk "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
)

// The upper limits of the groups that durations are counted in, in seconds. There
// are few, as a service may charge for each group of each route and query.
var (
	requestTimes = []float64{.01, .05, .1, .25, .5, 1, 2.5, 10}
	queryTimes   = []float64{.001, .005, .025, .1, .5, 2.5, 10}
	jobTimes     = []float64{.1, 1, 10, 60, 600, 3600}
)

// Metrics is the numbers of one process.
type Metrics struct {
	provider *sdk.MeterProvider
	meter    metric.Meter
	logger   *slog.Logger

	requests metric.Float64Histogram
	queries  metric.Float64Histogram
	jobs     metric.Float64Histogram
	emails   metric.Int64Counter
}

// Start sends the metrics once a minute until Stop, to where the standard
// OTEL_EXPORTER_OTLP_ variables say. A service that cannot be reached never
// holds up the app; shipLogs in internal/cli reports it.
func Start(ctx context.Context, version string, logger *slog.Logger) (*Metrics, error) {
	exporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, err
	}
	return New(ctx, sdk.NewPeriodicReader(exporter), version, logger)
}

// New makes the metrics, for reader to read.
func New(
	ctx context.Context,
	reader sdk.Reader,
	version string,
	logger *slog.Logger,
) (*Metrics, error) {
	about, err := About(ctx, version)
	if err != nil {
		return nil, err
	}
	provider := sdk.NewMeterProvider(sdk.WithReader(reader), sdk.WithResource(about))
	m := &Metrics{provider: provider, meter: provider.Meter("app"), logger: logger}

	// The names of the first two are OpenTelemetry's own, which services know.
	m.requests = m.durations(
		"http.server.request.duration",
		"How long web requests took, leaving out streams.",
		requestTimes,
	)
	m.queries = m.durations(
		"db.client.operation.duration",
		"How long queries took, by their name in db/queries.",
		queryTimes,
	)
	m.jobs = m.durations(
		"app.job.duration",
		"How long each try at a background job took.",
		jobTimes,
	)
	m.emails, err = m.meter.Int64Counter(
		"app.emails",
		metric.WithDescription("Emails given to the mail server, by whether it took them."),
	)
	m.check(err)
	return m, nil
}

// instance tells this process from the others that run the app.
var instance = domain.NewID()

// About says which app, version and process something is from. The logs carry it
// too, so that a service can put the two side by side.
func About(ctx context.Context, version string) (*resource.Resource, error) {
	return resource.New(
		ctx,
		resource.WithAttributes(
			attribute.String("service.name", "app"),
			attribute.String("service.version", version),
			attribute.String("service.instance.id", instance),
		),
		resource.WithFromEnv(), // OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES win
	)
}

// Stop sends what has not been sent.
func (m *Metrics) Stop(ctx context.Context) error { return m.provider.Shutdown(ctx) }

// check logs a metric that cannot be made, which only a mistake in its name causes.
func (m *Metrics) check(err error) {
	if err != nil {
		m.logger.Error("metrics", "error", err)
	}
}

func (m *Metrics) durations(name, about string, limits []float64) metric.Float64Histogram {
	h, err := m.meter.Float64Histogram(
		name,
		metric.WithUnit("s"),
		metric.WithDescription(about),
		metric.WithExplicitBucketBoundaries(limits...),
	)
	m.check(err)
	return h
}

// Request records a web request. route is its pattern in the route table, never
// the address asked for.
func (m *Metrics) Request(route, method string, status int, took time.Duration) {
	m.requests.Record(
		context.Background(),
		took.Seconds(),
		metric.WithAttributes(
			attribute.String("http.route", route),
			attribute.String("http.request.method", method),
			attribute.Int("http.response.status_code", status),
		),
	)
}

// Query records a query. One with no name, such as BEGIN, is "other".
func (m *Metrics) Query(name string, took time.Duration, failed bool) {
	if name == "" {
		name = "other"
	}
	about := []attribute.KeyValue{
		attribute.String("db.system.name", "postgresql"),
		attribute.String("db.query.summary", name),
	}
	if failed {
		about = append(about, attribute.String("error.type", "_OTHER"))
	}
	m.queries.Record(context.Background(), took.Seconds(), metric.WithAttributes(about...))
}

// Job records one try at a background job.
func (m *Metrics) Job(kind, result string, took time.Duration) {
	m.jobs.Record(
		context.Background(),
		took.Seconds(),
		metric.WithAttributes(
			attribute.String("kind", kind),
			attribute.String("result", result),
		),
	)
}

// Email records an email the mail server took or refused.
func (m *Metrics) Email(sent bool) {
	result := "sent"
	if !sent {
		result = "refused"
	}
	m.emails.Add(
		context.Background(),
		1,
		metric.WithAttributes(attribute.String("result", result)),
	)
}

// Gauge sends a number that is read each time.
func (m *Metrics) Gauge(name, about string, read func() int) {
	_, err := m.meter.Int64ObservableGauge(
		name,
		metric.WithDescription(about),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			o.Observe(int64(read()))
			return nil
		}),
	)
	m.check(err)
}

// Pool sends the state of the database connections.
func (m *Metrics) Pool(read func() postgres.Stats) {
	m.Gauge(
		"app.db.connections.in_use",
		"Database connections in use.",
		func() int { return int(read().InUse) },
	)
	m.Gauge(
		"app.db.connections.max",
		"The most database connections this process may open.",
		func() int { return int(read().Max) },
	)
	_, err := m.meter.Float64ObservableCounter(
		"app.db.connections.wait",
		metric.WithUnit("s"),
		metric.WithDescription("Time spent waiting for a database connection to be free."),
		metric.WithFloat64Callback(func(_ context.Context, o metric.Float64Observer) error {
			o.Observe(read().Waited.Seconds())
			return nil
		}),
	)
	m.check(err)
}

// Due is how many are waiting that could be done now, and how long the oldest has
// waited.
type Due func(context.Context) (waiting int64, oldest time.Duration, err error)

// dueTimeout keeps a slow database from holding up the other metrics.
const dueTimeout = 2 * time.Second

// Queues sends how much work is due in each queue, by its name. The queues are in
// the database, so every process sends the same numbers.
func (m *Metrics) Queues(queues map[string]Due) {
	waiting, err := m.meter.Int64ObservableGauge(
		"app.queue.due",
		metric.WithDescription("Work that is waiting and could be done now."),
	)
	m.check(err)
	oldest, err := m.meter.Float64ObservableGauge(
		"app.queue.oldest_due",
		metric.WithUnit("s"),
		metric.WithDescription("How long the oldest work that is due has waited."),
	)
	m.check(err)

	read := func(ctx context.Context, o metric.Observer) error {
		ctx, cancel := context.WithTimeout(ctx, dueTimeout)
		defer cancel()
		for name, due := range queues {
			n, waited, err := due(ctx)
			if err != nil {
				// Not returned: nothing at all would be sent, just when the
				// database is down and the rest matters most.
				m.logger.Warn("metrics: reading a queue", "queue", name, "error", err)
				continue
			}
			queue := metric.WithAttributes(attribute.String("queue", name))
			o.ObserveInt64(waiting, n, queue)
			o.ObserveFloat64(oldest, waited.Seconds(), queue)
		}
		return nil
	}
	_, err = m.meter.RegisterCallback(read, waiting, oldest)
	m.check(err)
}
