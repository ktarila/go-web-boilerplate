package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/style"
)

// How commands talk: the equivalent of SymfonyStyle.

// Success reports that something worked. Silent under --json, whose output
// must hold nothing but JSON.
func (a *App) Success(format string, args ...any) {
	if !a.json {
		fmt.Fprintln(a.Out, a.paint().Green("✓ ")+fmt.Sprintf(format, args...))
	}
}

// JSON prints v.
func (a *App) JSON(v any) error {
	enc := json.NewEncoder(a.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Next lists what is left for the person to do. Silent under --json.
func (a *App) Next(steps ...string) {
	if a.json {
		return
	}
	paint := a.paint()
	fmt.Fprintln(a.Out, "\n"+paint.Bold("Next"))
	for i, step := range steps {
		fmt.Fprintf(a.Out, "  %s %s\n", paint.Cyan(fmt.Sprintf("%d.", i+1)), step)
	}
}

// Table prints rows in columns, under their headings. A column without a heading is
// named "", and a table with none has no line of them.
func (a *App) Table(head []string, rows [][]string) {
	paint := a.paint()
	widths := make([]int, len(head))
	titles := make([]string, len(head))
	for i, h := range head {
		titles[i] = strings.ToUpper(h)
	}
	for _, row := range append([][]string{titles}, rows...) {
		for i, cell := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	// Padded before it is painted, as the codes for colour take no room on screen.
	line := func(row []string, colour func(string) string) {
		var out strings.Builder
		for i, cell := range row {
			out.WriteString(colour(cell))
			if i < len(row)-1 {
				out.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)+3))
			}
		}
		fmt.Fprintln(a.Out, out.String())
	}

	if strings.Join(titles, "") != "" {
		line(titles, paint.Bold)
	}
	for _, row := range rows {
		line(row, func(cell string) string { return stateColour(paint, cell) })
	}
}

// stateColour paints a cell that says how something went, the same in every table.
func stateColour(paint style.Paint, cell string) string {
	word, _, _ := strings.Cut(cell, " ")
	switch {
	case cell == "not set up", cell == "deactivated", cell == "pending", cell == "queued":
		return paint.Yellow(cell)
	case cell == "failed", cell == "removed":
		return paint.Red(cell)
	case cell == "ok", cell == "active", cell == "sent", cell == "succeeded", cell == "new":
		return paint.Green(cell)
	case word == "applied":
		return paint.Green(cell)
	case cell == "changed":
		return paint.Cyan(cell)
	}
	return cell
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
	paint := a.errPaint()
	fmt.Fprintf(a.Err, "%s %s %s ", paint.Yellow("?"), paint.Bold(question), paint.Dim("[y/N]"))
	line, _ := a.line()
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return nil
	}
	return errNotConfirmed
}

// Ask asks a question and returns the answer.
func (a *App) Ask(question string) (string, error) {
	a.prompt(question)
	line, err := a.line()
	if errors.Is(err, errNotConfirmed) {
		return "", err
	}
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
		a.prompt(question)
		defer fmt.Fprintln(a.Err)
		before, err := term.GetState(int(f.Fd()))
		if err != nil {
			return "", err
		}
		typed, err := a.unlessStopped(func() (string, error) {
			b, err := term.ReadPassword(int(f.Fd()))
			return string(b), err
		})
		if errors.Is(err, errNotConfirmed) { // or the terminal would stay silent
			err = errors.Join(err, term.Restore(int(f.Fd()), before))
		}
		return typed, err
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
	return a.unlessStopped(func() (string, error) { return a.lines.ReadString('\n') })
}

// unlessStopped waits for read, or for Ctrl-C. Main catches that signal, so a read that
// nothing watched over would carry on waiting.
func (a *App) unlessStopped(read func() (string, error)) (string, error) {
	type answer struct {
		text string
		err  error
	}
	got := make(chan answer, 1)
	go func() {
		text, err := read()
		got <- answer{text, err}
	}()
	select {
	case r := <-got:
		return r.text, r.err
	case <-a.stopped:
		fmt.Fprintln(a.Err)
		return "", errNotConfirmed
	}
}

// prompt shows a question, and where its answer is typed.
func (a *App) prompt(question string) {
	paint := a.errPaint()
	asked := strings.TrimLeft(question, " ") // an indented one is part of the one above
	indent := question[:len(question)-len(asked)]
	fmt.Fprintf(a.Err, "%s%s %s %s ", indent, paint.Cyan("?"), asked, paint.Dim("›"))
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

// paint styles what goes to Out, and errPaint what goes to Err: one may be a terminal
// while the other is a file.
func (a *App) paint() style.Paint    { return style.Paint(coloured(a.Out)) }
func (a *App) errPaint() style.Paint { return style.Paint(coloured(a.Err)) }

// coloured reports whether w is read on a terminal that shows colour.
func coloured(w io.Writer) bool {
	return os.Getenv("NO_COLOR") == "" && terminal(w)
}

// terminal reports whether w is read by a person as it is written.
func terminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
