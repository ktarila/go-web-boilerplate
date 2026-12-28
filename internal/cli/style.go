package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// How commands talk: the equivalent of SymfonyStyle.

// Success reports that something worked. Silent under --json, whose output
// must hold nothing but JSON.
func (a *App) Success(format string, args ...any) {
	if !a.json {
		fmt.Fprintln(a.Out, a.green("✓ ")+fmt.Sprintf(format, args...))
	}
}

// JSON prints v.
func (a *App) JSON(v any) error {
	enc := json.NewEncoder(a.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Table prints rows in columns.
func (a *App) Table(head []string, rows [][]string) {
	w := tabwriter.NewWriter(a.Out, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, strings.ToUpper(strings.Join(head, "\t")))
	for _, r := range rows {
		fmt.Fprintln(w, strings.Join(r, "\t"))
	}
	w.Flush()
}

var errNotConfirmed = errors.New("stopped; nothing was changed")

// Confirm asks before something that cannot be undone. Without a person to
// ask, --yes is needed.
func (a *App) Confirm(question string) error {
	if a.yes {
		return nil
	}
	if f, ok := a.In.(*os.File); ok && !term.IsTerminal(int(f.Fd())) {
		return errors.New("this needs confirmation; add --yes to run it in a script")
	}
	fmt.Fprintf(a.Err, "%s [y/N] ", question)
	line, _ := a.line()
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return nil
	}
	return errNotConfirmed
}

// Ask asks a question and returns the answer.
func (a *App) Ask(question string) (string, error) {
	fmt.Fprintf(a.Err, "%s: ", question)
	line, err := a.line()
	if err != nil && line == "" {
		return "", errors.New("no answer was given")
	}
	return strings.TrimSpace(line), nil
}

// AskPassword asks for a new password, twice, without showing it. It is
// never an option on the command: those are kept in the shell's history and
// seen by anyone who lists what is running. A script can pipe it in.
func (a *App) AskPassword() (string, error) {
	f, ok := a.In.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		line, err := a.line()
		if err != nil && line == "" {
			return "", errors.New("this asks for a password; type it, or pipe it in")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	hidden := func(question string) (string, error) {
		fmt.Fprintf(a.Err, "%s: ", question)
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(a.Err)
		return string(b), err
	}
	first, err := hidden("Password")
	if err != nil {
		return "", err
	}
	again, err := hidden("Again")
	if err != nil {
		return "", err
	}
	if first != again {
		return "", errors.New("those two are not the same")
	}
	return first, nil
}

// line reads one line, leaving the rest for the next question.
func (a *App) line() (string, error) {
	if a.lines == nil {
		a.lines = bufio.NewReader(a.In)
	}
	return a.lines.ReadString('\n')
}

// when shows a time as people here read it.
func when(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.In(domain.Zone).Format("2 Jan 2006 15:04")
}

// refuseInProduction guards the commands that destroy or invent data. No
// option overrides it.
func refuseInProduction(cfg *config.Config, command string) error {
	if cfg.IsProd() {
		return fmt.Errorf("%s does not run in production", command)
	}
	return nil
}

func (a *App) green(s string) string { return a.colour("32", s) }
func (a *App) red(s string) string   { return a.colour("31", s) }

// coloured reports whether what is printed is read on a terminal that shows colour.
func (a *App) coloured() bool {
	f, ok := a.Out.(*os.File)
	return ok && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(f.Fd()))
}

func (a *App) colour(code, s string) string {
	if !a.coloured() {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
