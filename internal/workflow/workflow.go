// Package workflow is a small state machine, as Symfony's Workflow component
// is: an item is in one place at a time, and only named transitions move it.
//
// It knows nothing about any feature. Each module defines its own workflows with
// New, and moves its items with Apply, inside its own transaction, after
// locking the item's row. A guard refuses a transition with a reason meant
// for the person ("Only an editor may approve this").
//
// Every transition needs a guard: Check fails, and the app does not start,
// while one is missing.
package workflow

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Place is where an item is.
type Place string

// Any is a workflow of any kind of item: what the app checks as it starts, and
// draws for people to read.
type Any interface {
	String() string
	Check() error
	Mermaid() string
}

// Transition moves an item from any of From to To.
type Transition struct {
	Name  string
	Label string // what the button says
	From  []Place
	To    Place
	// Implied is one made by doing something else, as a payment settles
	// an invoice. It has no button, and nobody asks for it by name.
	Implied bool
}

// Guard says whether actor may make a transition on subject: nil if so,
// otherwise why not (a domain.Rule, or domain.ErrForbidden).
type Guard[T any] func(ctx context.Context, actor domain.Actor, subject T) error

// Workflow is the places and transitions of one kind of item, T.
type Workflow[T any] struct {
	Name        string
	Initial     Place
	Places      []Place
	Transitions []Transition
	guards      map[string][]Guard[T]
}

// New makes a workflow. It panics on a mistake in the definition, which is
// fixed in code and found by any test that loads the package.
func New[T any](
	name string,
	initial Place,
	places []Place,
	transitions ...Transition,
) *Workflow[T] {
	w := &Workflow[T]{
		Name:        name,
		Initial:     initial,
		Places:      places,
		Transitions: transitions,
		guards:      map[string][]Guard[T]{},
	}
	if !slices.Contains(places, initial) {
		panic(
			fmt.Sprintf(
				"workflow %s: the initial place %q is not one of its places",
				name,
				initial,
			),
		)
	}
	seen := map[string]bool{}
	for _, t := range transitions {
		if t.Name == "" || seen[t.Name] {
			panic(fmt.Sprintf("workflow %s: transition %q is unnamed or named twice", name, t.Name))
		}
		seen[t.Name] = true
		for _, p := range append(slices.Clone(t.From), t.To) {
			if !slices.Contains(places, p) {
				panic(
					fmt.Sprintf(
						"workflow %s: transition %s uses %q, which is not one of its places",
						name,
						t.Name,
						p,
					),
				)
			}
		}
		if len(t.From) == 0 {
			panic(fmt.Sprintf("workflow %s: transition %s starts nowhere", name, t.Name))
		}
	}
	return w
}

// String is its name.
func (w *Workflow[T]) String() string { return w.Name }

func (w *Workflow[T]) transition(name string) (Transition, bool) {
	i := slices.IndexFunc(w.Transitions, func(t Transition) bool { return t.Name == name })
	if i < 0 {
		return Transition{}, false
	}
	return w.Transitions[i], true
}

// Guard adds a guard to a transition. Every guard must agree.
func (w *Workflow[T]) Guard(transition string, g Guard[T]) {
	if _, ok := w.transition(transition); !ok {
		panic(fmt.Sprintf("workflow %s: no transition %s", w.Name, transition))
	}
	w.guards[transition] = append(w.guards[transition], g)
}

// Check reports the transitions nobody has guarded, which nobody could make.
func (w *Workflow[T]) Check() error {
	var missing []string
	for _, t := range w.Transitions {
		if len(w.guards[t.Name]) == 0 {
			missing = append(missing, t.Name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("workflow %s has no guard for %s", w.Name, strings.Join(missing, ", "))
}

// Can says whether actor may make the transition from where the subject is:
// nil if so, otherwise why not.
func (w *Workflow[T]) Can(
	ctx context.Context,
	actor domain.Actor,
	at Place,
	transition string,
	subject T,
) error {
	t, ok := w.transition(transition)
	if !ok {
		return fmt.Errorf("workflow %s: no transition %s", w.Name, transition)
	}
	if !slices.Contains(t.From, at) {
		return domain.Rule(fmt.Sprintf("It cannot be done now: it is at %s.", Label(at)))
	}
	if len(w.guards[t.Name]) == 0 {
		// A transition nobody has guarded is never open: a forgotten guard
		// must not let everyone through.
		return domain.ErrForbidden
	}
	for _, g := range w.guards[t.Name] {
		if err := g(ctx, actor, subject); err != nil {
			return err
		}
	}
	return nil
}

// Offers says whether a person may ask for the transition by name: there is
// one, and it is not implied. Whether they may make it is for Can.
func (w *Workflow[T]) Offers(transition string) bool {
	t, ok := w.transition(transition)
	return ok && !t.Implied
}

// Option is a transition, and whether the person may make it now.
type Option struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	// Reason says why not, when it is refused for a reason the person can
	// act on. Transitions refused outright are left out.
	Reason string `json:"reason,omitempty"`
}

// Options is every transition leaving where the subject is that actor may
// see: those they may make, and those refused with a reason. The page shows a
// button for each.
func (w *Workflow[T]) Options(
	ctx context.Context,
	actor domain.Actor,
	at Place,
	subject T,
) []Option {
	out := []Option{}
	for _, t := range w.Transitions {
		if t.Implied || !slices.Contains(t.From, at) {
			continue
		}
		err := w.Can(ctx, actor, at, t.Name, subject)
		var rule *domain.RuleError
		switch {
		case err == nil:
			out = append(out, Option{Name: t.Name, Label: t.Label})
		case errors.As(err, &rule):
			out = append(out, Option{Name: t.Name, Label: t.Label, Reason: rule.Message})
		}
	}
	return out
}

// Apply makes a transition, within the caller's transaction, on a subject
// whose row the caller has locked. It checks the guards again, calls save
// with the new place, and adds a line to the subject's history.
func (w *Workflow[T]) Apply(
	ctx context.Context,
	q *store.Queries,
	actor domain.Actor,
	subjectID string,
	at Place,
	transition, reason string,
	subject T,
	save func(to Place) error,
) (Place, error) {
	if err := w.Can(ctx, actor, at, transition, subject); err != nil {
		return at, err
	}
	t, _ := w.transition(transition)
	if err := save(t.To); err != nil {
		return at, err
	}
	return t.To, q.InsertWorkflowHistory(ctx, store.InsertWorkflowHistoryParams{
		ID:         domain.NewID(),
		Workflow:   w.Name,
		SubjectID:  subjectID,
		Transition: t.Name,
		FromPlace:  string(at),
		ToPlace:    string(t.To),
		Reason:     reason,
	})
}

// Start records an item's first place, in its history.
func (w *Workflow[T]) Start(ctx context.Context, q *store.Queries, subjectID, reason string) error {
	return q.InsertWorkflowHistory(ctx, store.InsertWorkflowHistoryParams{
		ID:         domain.NewID(),
		Workflow:   w.Name,
		SubjectID:  subjectID,
		Transition: "",
		FromPlace:  "",
		ToPlace:    string(w.Initial),
		Reason:     reason,
	})
}

// Label is a place as people read it: "in_review" is "in review".
func Label(p Place) string { return strings.ReplaceAll(string(p), "_", " ") }

// Mermaid draws the workflow as a Mermaid state diagram, for people to check.
func (w *Workflow[T]) Mermaid() string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: %s\n---\nstateDiagram-v2\n    [*] --> %s\n", w.Name, w.Initial)
	for _, t := range w.Transitions {
		for _, from := range t.From {
			fmt.Fprintf(&b, "    %s --> %s: %s\n", from, t.To, t.Label)
		}
	}
	for _, p := range w.Places {
		if !slices.ContainsFunc(w.Transitions, func(t Transition) bool { return slices.Contains(t.From, p) }) {
			fmt.Fprintf(&b, "    %s --> [*]\n", p)
		}
	}
	return b.String()
}
