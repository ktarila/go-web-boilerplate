package tracing

import (
	"context"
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
