package cli

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/config"
)

func run(t *testing.T, env, typed string, args ...string) (code int, out, errs string) {
	t.Helper()
	var o, e bytes.Buffer
	a := &App{Version: "1.2.3", In: strings.NewReader(typed), Out: &o, Err: &e}
	a.config = &config.Config{Env: env, DatabaseURL: "postgres://u:hunter2@127.0.0.1:1/nowhere"}
	code = a.Run(context.Background(), args)
	return code, o.String(), e.String()
}

func TestTheListOfCommands(t *testing.T) {
	code, out, _ := run(t, "dev", "")
	for _, want := range []string{
		"General",
		"Database",
		"serve",
		"doctor",
		"db:migrate",
		"openapi:dump",
	} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("exit %d, no %q in:\n%s", code, want, out)
		}
	}
}

func TestAMistypedCommandFails(t *testing.T) {
	for _, args := range [][]string{{"db:migrat"}, {"serve", "extra"}, {"version", "--nope"}} {
		if code, _, errs := run(t, "dev", "", args...); code != 1 || errs == "" {
			t.Errorf("%v: exit %d, %q", args, code, errs)
		}
	}
}

func TestJSONIsNothingButJSON(t *testing.T) {
	_, out, _ := run(t, "dev", "", "version", "--json")
	if strings.TrimSpace(out) != "{\n  \"version\": \"1.2.3\"\n}" {
		t.Errorf("%q", out)
	}
}

// Main catches Ctrl-C, so a question has to watch for it.
func TestCtrlCStopsAtAQuestion(t *testing.T) {
	never, _ := io.Pipe()
	var out, errs bytes.Buffer
	a := &App{In: never, Out: &out, Err: &errs}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if code := a.Run(ctx, []string{"feature:new", "notices"}); code != 1 {
		t.Errorf("exit %d", code)
	}
	if !strings.Contains(errs.String(), "nothing was changed") {
		t.Errorf("%q", errs.String())
	}
}

func TestTablesLineUp(t *testing.T) {
	var out bytes.Buffer
	a := &App{Out: &out}
	a.Table([]string{"name", "state", ""}, [][]string{{"Adé", "active", "x"}, {"Bo", "failed", ""}})
	want := "NAME   STATE    \nAdé    active   x\nBo     failed   \n"
	if out.String() != want {
		t.Errorf("%q, not %q", out.String(), want)
	}
}

// The database URL leads nowhere, so a command that got past its guard
// fails with a different error.
func TestDestructiveCommandsAreGuarded(t *testing.T) {
	for _, command := range []string{"db:reset", "db:seed"} {
		if _, _, errs := run(t, "prod", "", command, "--yes"); !strings.Contains(errs, "does not run in production") {
			t.Errorf("%s in production: %s", command, errs)
		}
	}
	for _, command := range []string{"db:reset", "db:rollback"} {
		for _, answer := range []string{"", "\n", "n\n"} {
			if _, _, errs := run(t, "dev", answer, command); !strings.Contains(errs, "nothing was changed") {
				t.Errorf("%s answered %q: %s", command, answer, errs)
			}
		}
		_, _, errs := run(t, "dev", "y\n", command)
		if strings.Contains(errs, "nothing was changed") || !strings.Contains(errs, "Error:") {
			t.Errorf("%s answered yes: %s", command, errs)
		}
		if strings.Contains(errs, "hunter2") {
			t.Errorf("%s shows the database password: %s", command, errs)
		}
	}
}
