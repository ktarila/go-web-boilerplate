package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

func featureNewCmd(a *App) *cobra.Command {
	var file string
	var apply bool
	c := &cobra.Command{
		Use:   "feature:new [NAME]",
		Short: "Write a new feature, from its table to its page and tests",
		Long: "Asks what the feature holds and who may do what, then shows every file it would write or\n" +
			"change, and writes them if you agree. With --spec the answers are read from a file.\n\n" +
			"It writes a list, a form that adds to it and, if you want, editing, deleting and files on\n" +
			"a record. It never replaces a feature that is there already, and never applies the\n" +
			"migration.",
		Example: "  app feature:new notices\n  app feature:new --spec notices.json --apply",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (len(args) == 0) == (file == "") {
				return errors.New("give the feature's name, or a spec with --spec")
			}
			spec, err := a.featureSpec(file, args)
			if err != nil {
				return err
			}
			return a.newFeature(cmd.Context(), spec, apply)
		},
	}
	c.Flags().StringVar(&file, "spec", "", "read the answers from this JSON file")
	c.Flags().BoolVar(&apply, "apply", false, "write the files without asking")
	return c
}

func (a *App) featureSpec(file string, args []string) (scaffold.Spec, error) {
	if file == "" {
		return a.guide().Spec(args[0])
	}
	f, err := os.Open(file)
	if err != nil {
		return scaffold.Spec{}, err
	}
	defer func() { _ = f.Close() }()
	return scaffold.ReadSpec(f)
}

// guide asks the questions of feature:new and import:new.
func (a *App) guide() scaffold.Guide {
	return scaffold.Guide{Out: a.Err, Ask: a.Ask, Paint: a.errPaint()}
}

func (a *App) newFeature(ctx context.Context, spec scaffold.Spec, apply bool) error {
	written, err := a.generate(apply, func(s *scaffold.Stage) error { return s.Feature(ctx, spec) })
	if err != nil || !written {
		return err
	}
	a.Success("The %s are written. Nothing has been done to the database.", spec.Title)
	a.Next("read the migration", "make migrate", "make check, then make e2e")
	return nil
}

// generate makes a change in a copy of the project, shows it, and writes it to the
// project if the person agrees. It reports whether it was written.
func (a *App) generate(apply bool, change func(*scaffold.Stage) error) (bool, error) {
	step, done := a.progress("Writing and checking the code, in a copy…")
	step("Copying the project")
	stage, err := scaffold.NewStage(".")
	if err != nil {
		done(false)
		return false, err
	}
	defer stage.Close()
	stage.Progress = step
	err = change(stage)
	done(err == nil)
	if err != nil {
		return false, fmt.Errorf("nothing was changed: %w", err)
	}
	changes, err := stage.Changes()
	if err != nil {
		return false, err
	}
	if err := stage.Diff(a.Out, changes, coloured(a.Out)); err != nil {
		return false, err
	}
	rows := make([][]string, len(changes))
	for i, c := range changes {
		rows[i] = []string{string(c.Kind), c.Name}
	}
	fmt.Fprintln(a.Out)
	a.Table([]string{"", "file"}, rows)

	if !apply {
		if f, ok := a.In.(*os.File); ok && !term.IsTerminal(int(f.Fd())) && !a.yes {
			a.Success("This is only what would change. Add APPLY=1, or --apply, to write it.")
			return false, nil
		}
		if err := a.Confirm(fmt.Sprintf("Write these %d files?", len(changes))); err != nil {
			return false, err
		}
	}
	return true, stage.Apply(changes)
}
