package tracing

import (
	"context"
	"encoding/json"
	"slices"
	"sync/atomic"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Who called and who was told may be somebody's personal details. So the trace, which
// production sends away, has only the roles and how many people, and the rest goes to Recent,
// for the Dev toolbar.

// detail is where the rest goes: what Start was given, and nil in production.
var detail atomic.Pointer[Recent]

// Gate is how a route decided whether to let its caller in.
type Gate struct {
	Needs   string   `json:"needs"` // what the route asks for, such as "one of the roles admin"
	Who     string   `json:"who"`   // only for the toolbar
	Holds   []string `json:"holds"` // the roles they have, those held by implication too
	Allowed bool     `json:"allowed"`
}

// Access notes how the route that ctx is in decided.
func Access(ctx context.Context, gate func() Gate) {
	span := trace.SpanFromContext(ctx)
	if !span.IsRecording() {
		return
	}
	g := gate()
	span.SetAttributes(
		attribute.String("app.gate.needs", g.Needs),
		attribute.StringSlice("app.gate.holds", g.Holds),
		attribute.Bool("app.gate.allowed", g.Allowed),
	)
	note(ctx, func(t *Trace) { t.Gate = &g })
}

// Told is one thing that people were told.
type Told struct {
	By    string   `json:"by"` // "app" for the bell, or "email"
	Title string   `json:"title"`
	Link  string   `json:"link,omitempty"`
	To    []string `json:"to"`
	// Note is anything else worth knowing, such as why it was not emailed.
	Note string `json:"note,omitempty"`
}

// Tell notes that so many people were told something, by "app" or "email". told is called only
// for the toolbar, where emails that say the same are one Told.
func Tell(ctx context.Context, by string, people int, told func() Told) {
	if work := workOf(ctx); work != nil {
		work.mu.Lock()
		if by == "email" {
			work.emailed += people
		} else {
			work.notified += people
		}
		work.mu.Unlock()
	}
	note(ctx, func(t *Trace) {
		new := told()
		new.By = by
		for i, old := range t.Told {
			if old.By == new.By && old.Title == new.Title && old.Link == new.Link &&
				old.Note == new.Note {
				t.Told[i].To = append(t.Told[i].To, new.To...)
				return
			}
		}
		t.Told = append(t.Told, new)
	})
}

// Started is a job, or an email, that was queued.
type Started struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// mostStarted is how many jobs a span names.
const mostStarted = 20

// Queued notes a job that was queued. Its own trace has the same id, as app.job.id.
func Queued(ctx context.Context, kind, id string) {
	if work := workOf(ctx); work != nil {
		work.mu.Lock()
		if len(work.queued) < mostStarted {
			work.queued = append(work.queued, id)
		}
		work.mu.Unlock()
	}
	note(ctx, func(t *Trace) { t.Started = append(t.Started, Started{kind, id}) })
}

// Offer is what a voter said each time it was asked whether to offer something, such as a
// button, by the action and the type of record.
type Offer struct {
	Action string `json:"action"`
	Record string `json:"record"`
	Voter  string `json:"voter"`
	File   string `json:"file,omitempty"`
	Line   int    `json:"line,omitempty"`
	Yes    int    `json:"yes"`
	No     int    `json:"no"`
	// Reasons is how often each reason was given, where one was.
	Reasons map[string]int `json:"reasons"`
}

// Offered notes a voter's answer about a button. It is only for the toolbar, as a page of
// rows asks hundreds of times.
func Offered(ctx context.Context, at Place, action, record string, granted bool, reason string) {
	note(ctx, func(t *Trace) {
		i := slices.IndexFunc(t.Offers, func(o *Offer) bool {
			return o.Action == action && o.Record == record && o.Voter == at.short()
		})
		if i < 0 {
			i = len(t.Offers)
			t.Offers = append(t.Offers, &Offer{
				Action:  action,
				Record:  record,
				Voter:   at.short(),
				File:    at.file,
				Line:    at.line,
				Reasons: map[string]int{},
			})
		}
		o := t.Offers[i]
		if granted {
			o.Yes++
			return
		}
		o.No++
		if reason != "" {
			o.Reasons[reason]++
		}
	})
}

// Change is a row that was written, as the audit log has it.
type Change struct {
	Action  string          `json:"action"` // created, changed or deleted
	Table   string          `json:"table"`
	ID      string          `json:"id"`
	Changes json.RawMessage `json:"changes"` // {"column": [before, after]}
}

// WantsChanges is whether the toolbar would show what a transaction changed.
func WantsChanges(ctx context.Context) bool {
	return detail.Load() != nil && trace.SpanFromContext(ctx).IsRecording()
}

// Changed notes what a transaction changed, once it is committed.
func Changed(ctx context.Context, changes []Change) {
	note(ctx, func(t *Trace) {
		if left := mostChanges - len(t.Changes); left < len(changes) {
			changes = changes[:left]
		}
		t.Changes = append(t.Changes, changes...)
	})
}

// mostChanges is how many changes are kept for each trace.
const mostChanges = 100

// Exchange is what a request sent, and what it was answered.
type Exchange struct {
	Method   string  `json:"method"`
	Path     string  `json:"path"`
	Query    []Field `json:"query"`
	Sent     Body    `json:"sent"`
	Answered Body    `json:"answered"`
}

// Body is the body of a request or an answer.
type Body struct {
	Type string `json:"type"`
	Size int64  `json:"size"`
	Text string `json:"text"` // empty if it is not text, or too large
}

// Exchanged notes what a request sent and was answered.
func Exchanged(ctx context.Context, e Exchange) {
	note(ctx, func(t *Trace) { t.exchange = &e })
}

// Exchange is what the request of a trace sent and was answered, if that is known.
func (r *Recent) Exchange(traceID string) (Exchange, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.traces {
		if t.ID == traceID && t.exchange != nil {
			return *t.exchange, true
		}
	}
	return Exchange{}, false
}

// asked is a query with its values, so that it can be explained.
type asked struct {
	sql  string
	args []any
}

// Asked is the text and the values of a query that is a step of a trace, if it is still known.
func (r *Recent) Asked(traceID, stepID string) (sql string, args []any, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.traces {
		if t.ID == traceID {
			q, ok := t.queries[stepID]
			return q.sql, q.args, ok
		}
	}
	return "", nil, false
}

// note changes the trace that ctx is in, if the toolbar has it.
func note(ctx context.Context, change func(*Trace)) {
	r := detail.Load()
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if t := r.of(ctx); t != nil {
		change(t)
	}
}
