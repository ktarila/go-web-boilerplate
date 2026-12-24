package workflow_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/workflow"
)

const (
	draft    workflow.Place = "draft"
	sent     workflow.Place = "sent"
	approved workflow.Place = "approved"
)

func flow() *workflow.Workflow[any] {
	return workflow.New[any](
		"letter",
		draft,
		[]workflow.Place{draft, sent, approved},
		workflow.Transition{Name: "send", Label: "Send", From: []workflow.Place{draft}, To: sent},
		workflow.Transition{
			Name:  "approve",
			Label: "Approve",
			From:  []workflow.Place{sent},
			To:    approved,
		},
		workflow.Transition{
			Name:  "recall",
			Label: "Recall",
			From:  []workflow.Place{sent},
			To:    draft,
		},
	)
}

var anyone = domain.Command("test")

func allow(context.Context, domain.Actor, any) error { return nil }

func TestATransitionIsOpenOnlyFromItsPlacesAndWhenEveryGuardAgrees(t *testing.T) {
	ctx := t.Context()
	w := flow()
	w.Guard("send", allow)
	if err := w.Can(ctx, anyone, draft, "send", nil); err != nil {
		t.Errorf("send from draft: %v", err)
	}
	var rule *domain.RuleError
	if err := w.Can(ctx, anyone, approved, "send", nil); !errors.As(err, &rule) {
		t.Errorf("send from approved: %v", err)
	}

	w.Guard("send", func(context.Context, domain.Actor, any) error {
		return domain.Rule("Sign it first.")
	})
	if err := w.Can(ctx, anyone, draft, "send", nil); err == nil || err.Error() != "Sign it first." {
		t.Errorf("a second guard refusing: %v", err)
	}
}

func TestATransitionNobodyGuardedIsNeverOpen(t *testing.T) {
	if err := flow().Can(t.Context(), anyone, sent, "approve", nil); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("approve with no guard: %v", err)
	}
}

func TestTheCheckNamesEveryTransitionNobodyGuarded(t *testing.T) {
	w := flow()
	w.Guard("send", allow)
	if err := w.Check(); err == nil || !strings.HasSuffix(err.Error(), "no guard for approve, recall") {
		t.Fatalf("check: %v", err)
	}
	w.Guard("approve", allow)
	w.Guard("recall", allow)
	if err := w.Check(); err != nil {
		t.Errorf("check with every guard: %v", err)
	}
}

func TestOptionsShowWhatMayBeDoneAndWhyNot(t *testing.T) {
	w := flow()
	w.Guard("approve", func(context.Context, domain.Actor, any) error {
		return domain.Rule("Wait for the deadline.")
	})
	w.Guard("recall", func(context.Context, domain.Actor, any) error { return domain.ErrForbidden })
	got := w.Options(t.Context(), anyone, sent, nil)
	want := []workflow.Option{{Name: "approve", Label: "Approve", Reason: "Wait for the deadline."}}
	if len(got) != 1 || got[0] != want[0] {
		t.Errorf("options: %+v; a refusal without a reason is left out", got)
	}
}

func TestAnImpliedTransitionIsNeverOffered(t *testing.T) {
	w := workflow.New[any]("letter", draft, []workflow.Place{draft, sent}, workflow.Transition{
		Name:    "send",
		Label:   "Send",
		From:    []workflow.Place{draft},
		To:      sent,
		Implied: true,
	})
	w.Guard("send", allow)
	if got := w.Options(t.Context(), anyone, draft, nil); len(got) != 0 {
		t.Errorf("options: %+v", got)
	}
	if w.Offers("send") || w.Offers("fly") || !flow().Offers("send") {
		t.Error("only a transition that exists and is not implied is offered")
	}
	if err := w.Can(t.Context(), anyone, draft, "send", nil); err != nil {
		t.Errorf("the module itself makes it: %v", err)
	}
}

func TestAMistakeInTheDefinitionPanics(t *testing.T) {
	for name, make := range map[string]func(){
		"unknown place": func() {
			workflow.New[any]("x", draft, []workflow.Place{draft}, workflow.Transition{
				Name: "go",
				From: []workflow.Place{draft},
				To:   sent,
			})
		},
		"initial not a place": func() { workflow.New[any]("x", sent, []workflow.Place{draft}) },
		"named twice": func() {
			t := workflow.Transition{Name: "go", From: []workflow.Place{draft}, To: draft}
			workflow.New[any]("x", draft, []workflow.Place{draft}, t, t)
		},
		"guard for nothing": func() { flow().Guard("fly", allow) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			make()
		})
	}
}

func TestTheDiagramShowsEveryTransitionAndEnd(t *testing.T) {
	m := flow().Mermaid()
	for _, line := range []string{
		"[*] --> draft",
		"draft --> sent: Send",
		"sent --> draft: Recall",
		"approved --> [*]",
	} {
		if !strings.Contains(m, line) {
			t.Errorf("missing %q in\n%s", line, m)
		}
	}
}
