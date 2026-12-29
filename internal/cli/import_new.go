package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

func importNewCmd(a *App) *cobra.Command {
	var file string
	var apply bool
	c := &cobra.Command{
		Use:   "import:new [FEATURE]",
		Short: "Write an import of an Excel, CSV or JSON file into a feature, to finish by hand",
		Long: "Asks for the fields, then shows the files it would write, and writes them if you agree.\n" +
			"With --spec the answers are read from a file.\n\n" +
			"It writes import.go in the feature's folder: a struct with its validation, and an action\n" +
			"that reads a file and logs each row. A command runs it. What happens to the rows is for\n" +
			"you to add.",
		Example: "  app import:new users\n  app import:new --spec import.json --apply",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (len(args) == 0) == (file == "") {
				return errors.New("give the feature's name, or a spec with --spec")
			}
			in, err := a.importSpec(file, args)
			if err != nil {
				return err
			}
			return a.newImport(cmd.Context(), in, apply)
		},
	}
	c.Flags().StringVar(&file, "spec", "", "read the answers from this JSON file")
	c.Flags().BoolVar(&apply, "apply", false, "write the files without asking")
	return c
}

func (a *App) importSpec(file string, args []string) (scaffold.Import, error) {
	if file == "" {
		return scaffold.Guide{Out: a.Err, Ask: a.Ask}.Import(args[0])
	}
	f, err := os.Open(file)
	if err != nil {
		return scaffold.Import{}, err
	}
	defer func() { _ = f.Close() }()
	return scaffold.ReadImport(f)
}

func (a *App) newImport(ctx context.Context, in scaffold.Import, apply bool) error {
	written, err := a.generate(apply, func(s *scaffold.Stage) error { return s.Import(ctx, in) })
	if err != nil || !written {
		return err
	}
	pkg, command := strings.ReplaceAll(in.Feature, "_", ""),
		strings.ReplaceAll(in.Feature, "_", "-")
	a.Success("The import is written. It logs each row until you change it.")
	fmt.Fprintf(a.Out, "Try it:    go run ./cmd/app import:%s FILE\n", command)
	fmt.Fprintf(a.Out, "Finish it: internal/%s/import.go\n", pkg)
	return nil
}

// readFile runs an import on a file.
func (a *App) readFile(
	ctx context.Context,
	name string,
	read func(p *app.App, file io.Reader) (int, error),
) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	return a.with(ctx, func(p *app.App) error {
		rows, err := read(p, file)
		if err != nil {
			return fmt.Errorf("%s was not imported:\n%w", name, err)
		}
		a.Success("%d rows read from %s", rows, name)
		return nil
	})
}
