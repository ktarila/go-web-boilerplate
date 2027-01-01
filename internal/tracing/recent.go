package tracing

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"go.opentelemetry.io/otel/codes"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
)

const (
	// most is how many traces are remembered, and mostSteps how many steps of each.
	most      = 100
	mostSteps = 1000
)

// Recent remembers the newest traces, in memory: for the toolbar in development, and for a
// command with --trace. Production has none.
type Recent struct {
	mu     sync.Mutex
	traces []*Trace // the oldest first
}

// Trace is what one request, job or command did.
type Trace struct {
	ID        string    `json:"id"`
	RequestID string    `json:"requestId,omitempty"`
	Kind      string    `json:"kind"` // request, job or command
	Name      string    `json:"name"`
	At        time.Time `json:"at"`
	Ms        float64   `json:"ms"`
	Status    int       `json:"status,omitempty"`
	Failed    bool      `json:"failed"`
	Steps     []Step    `json:"steps"` // in the order they began
	Logs      []Line    `json:"logs"`  // the lines of the log it wrote
	Gate      *Gate     `json:"gate,omitempty"`
	Told      []Told    `json:"told"`
	Offers    []*Offer  `json:"offers"`
	Changes   []Change  `json:"changes"`
	Started   []Started `json:"started"`
	JobID     string    `json:"jobId,omitempty"`
	Try       int       `json:"try,omitempty"`
	// Left is how many steps there were no room for.
	Left int `json:"left,omitempty"`

	root trace.SpanID
	done bool

	queries  map[string]asked // by the id of the step
	exchange *Exchange
}

// Step is one thing that it did.
type Step struct {
	ID     string  `json:"id"`
	Within string  `json:"within,omitempty"` // the step it is part of
	Kind   string  `json:"kind"`             // handler, action, voter, query, call or job
	Name   string  `json:"name"`
	File   string  `json:"file,omitempty"`
	Line   int     `json:"line,omitempty"`
	From   float64 `json:"from"` // milliseconds since the trace began
	Ms     float64 `json:"ms"`
	Error  string  `json:"error,omitempty"` // its type
	// Path is the methods that led to an action, the nearest first.
	Path string `json:"path,omitempty"`
	SQL  string `json:"sql,omitempty"`
	// Service is what a call asked, such as "GET ecm.example.com", and Status its answer.
	Service string `json:"service,omitempty"`
	Status  int    `json:"status,omitempty"`
	// Values is the values of the query, and Rows how many it returned or changed.
	Values  []string `json:"values,omitempty"`
	Rows    int      `json:"rows"`
	Asked   string   `json:"asked,omitempty"`
	Record  string   `json:"record,omitempty"` // the type of what a voter was asked about
	Granted bool     `json:"granted,omitempty"`
	Reason  string   `json:"reason,omitempty"`
}

// OnStart makes room for a trace.
func (r *Recent) OnStart(_ context.Context, s sdk.ReadWriteSpan) {
	if s.Parent().IsValid() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	t := &Trace{
		ID:    s.SpanContext().TraceID().String(),
		Name:  s.Name(),
		At:    s.StartTime(),
		Steps: []Step{},
		Logs:  []Line{},
		Told:  []Told{},

		Offers:  []*Offer{},
		Changes: []Change{},
		Started: []Started{},
		queries: map[string]asked{},
		root:    s.SpanContext().SpanID(),
	}
	for _, a := range s.Attributes() {
		if a.Key == "app.request_id" {
			t.RequestID = a.Value.AsString()
		}
	}
	r.traces = append(r.traces, t)
	if len(r.traces) > most {
		r.traces = slices.Delete(r.traces, 0, len(r.traces)-most)
	}
}

// OnEnd adds a step to its trace, or finishes the trace.
func (r *Recent) OnEnd(s sdk.ReadOnlySpan) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := s.SpanContext().TraceID().String()
	i := slices.IndexFunc(r.traces, func(t *Trace) bool { return t.ID == id })
	if i < 0 {
		return
	}
	t := r.traces[i]
	ms := float64(s.EndTime().Sub(s.StartTime()).Microseconds()) / 1000
	if s.SpanContext().SpanID() == t.root {
		t.finish(s, ms)
		return
	}
	if len(t.Steps) == mostSteps {
		t.Left++
		return
	}
	step := stepOf(s, t, ms)
	if q, ok := t.queries[step.ID]; ok {
		step.Values = values(q.sql, q.args)
	}
	t.Steps = append(t.Steps, step)
}

func (t *Trace) finish(s sdk.ReadOnlySpan, ms float64) {
	t.done, t.Ms, t.Failed = true, ms, s.Status().Code == codes.Error
	t.Kind = "command"
	for _, a := range s.Attributes() {
		switch a.Key {
		case "http.route":
			t.Kind = "request"
		case "app.job.kind":
			t.Kind = "job"
		case "app.job.id":
			t.JobID = a.Value.AsString()
		case "app.job.try":
			t.Try = int(a.Value.AsInt64())
		case "http.response.status_code":
			t.Status = int(a.Value.AsInt64())
		}
	}
	slices.SortStableFunc(t.Steps, func(a, b Step) int {
		if a.From < b.From {
			return -1
		}
		if a.From > b.From {
			return 1
		}
		return 0
	})
}

func stepOf(s sdk.ReadOnlySpan, t *Trace, ms float64) Step {
	step := Step{
		ID:   s.SpanContext().SpanID().String(),
		Kind: "handler",
		Name: s.Name(),
		From: float64(s.StartTime().Sub(t.At).Microseconds()) / 1000,
		Ms:   ms,
	}
	if s.Parent().SpanID() != t.root {
		step.Within = s.Parent().SpanID().String()
	}
	if s.SpanKind() == trace.SpanKindClient {
		step.Kind = "call"
	}
	method := ""
	for _, a := range s.Attributes() {
		switch a.Key {
		case "code.file.path":
			step.File = a.Value.AsString()
		case "code.line.number":
			step.Line = int(a.Value.AsInt64())
		case "code.stacktrace":
			step.Path = a.Value.AsString()
			if step.Kind != "call" {
				step.Kind = "action"
			}
		case "http.request.method":
			method = a.Value.AsString()
		case "server.address":
			step.Service = a.Value.AsString()
		case "http.response.status_code":
			step.Status = int(a.Value.AsInt64())
		case "error.type":
			step.Error = a.Value.AsString()
		case "db.query.summary":
			step.Kind = "query"
		case "db.query.text":
			step.SQL = a.Value.AsString()
		case "db.response.returned_rows":
			step.Rows = int(a.Value.AsInt64())
		case "app.action":
			step.Kind, step.Asked = "voter", a.Value.AsString()
		case "app.record":
			step.Record = a.Value.AsString()
		case "app.reason":
			step.Reason = a.Value.AsString()
		case "app.granted":
			step.Granted = a.Value.AsBool()
		case "app.job.kind":
			step.Kind = "job"
		}
	}
	if step.Service != "" {
		step.Service = method + " " + step.Service
	}
	return step
}

// of is the trace that ctx is in, or nil. By the time the request log writes its line the
// trace is over, and the context has the request's id and no longer the trace's.
func (r *Recent) of(ctx context.Context) *Trace {
	request, id := reqctx.RequestID(ctx), trace.SpanContextFromContext(ctx).TraceID()
	for _, t := range slices.Backward(r.traces) {
		if id.IsValid() && t.ID == id.String() || !id.IsValid() && request != "" && t.RequestID == request {
			return t
		}
	}
	return nil
}

// Shutdown has nothing to do.
func (r *Recent) Shutdown(context.Context) error { return nil }

// ForceFlush has nothing to do.
func (r *Recent) ForceFlush(context.Context) error { return nil }

// List is the traces that are over, the newest first.
func (r *Recent) List() []Trace {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Trace{}
	for _, t := range slices.Backward(r.traces) {
		if t.done {
			copied := *t
			copied.Steps, copied.Logs = slices.Clone(t.Steps), slices.Clone(t.Logs)
			copied.Changes, copied.Started = slices.Clone(t.Changes), slices.Clone(t.Started)
			copied.Offers = []*Offer{}
			for _, o := range t.Offers {
				same := *o
				same.Reasons = maps.Clone(o.Reasons)
				copied.Offers = append(copied.Offers, &same)
			}
			copied.Told = slices.Clone(t.Told)
			for i, told := range copied.Told {
				copied.Told[i].To = slices.Clone(told.To)
			}
			out = append(out, copied)
		}
	}
	return out
}

// Write prints a trace as a tree, for a terminal.
func (t Trace) Write(w io.Writer) {
	out := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(out, "%s\t%.1f ms\t\n", t.Name, t.Ms)
	known := map[string]bool{}
	for _, s := range t.Steps {
		known[s.ID] = true
	}
	within := map[string][]Step{}
	for _, s := range t.Steps {
		if !known[s.Within] {
			s.Within = "" // the one it was part of was left out
		}
		within[s.Within] = append(within[s.Within], s)
	}
	var write func(id, indent string)
	write = func(id, indent string) {
		for _, s := range within[id] {
			at := s.File
			if s.Line > 0 {
				at = fmt.Sprintf("%s:%d", s.File, s.Line)
			}
			if s.Kind == "voter" {
				at += map[bool]string{true: "  granted ", false: "  refused "}[s.Granted] + s.Asked
			}
			if s.Error != "" {
				at += "  failed: " + s.Error
			}
			_, _ = fmt.Fprintf(out, "%s%s\t%.1f ms\t%s\n", indent, s.Name, s.Ms, at)
			write(s.ID, indent+"  ")
		}
	}
	write("", "  ")
	if t.Left > 0 {
		_, _ = fmt.Fprintf(out, "  and %d more steps\t\t\n", t.Left)
	}
	_ = out.Flush()
}

// withoutName is a query without the line that names it.
func withoutName(sql string) string {
	if first, rest, ok := strings.Cut(sql, "\n"); ok && strings.HasPrefix(first, "-- name:") {
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(sql)
}
