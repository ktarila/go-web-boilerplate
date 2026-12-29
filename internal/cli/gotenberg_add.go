package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

func gotenbergAddCmd(a *App) *cobra.Command {
	var apply bool
	c := &cobra.Command{
		Use:   "gotenberg:add",
		Short: "Add PDFs: the Gotenberg service, and internal/pdf, which prints HTML with it",
		Long: "Adds Gotenberg to the Docker services, and internal/pdf: a layout for documents, and\n" +
			"methods that print a template, or HTML of your own, as the body of one.\n" +
			"It shows every change first, and writes them if you agree. The image is about 1 GB.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			written, err := a.generate(apply, func(s *scaffold.Stage) error {
				return s.Gotenberg(cmd.Context())
			})
			if err != nil || !written {
				return err
			}
			a.Success("PDFs are added. Next:")
			fmt.Fprintln(
				a.Out,
				"  1. add this line to your .env: APP_GOTENBERG_URL=http://127.0.0.1:3040",
			)
			fmt.Fprintln(a.Out, "  2. make up, which fetches and starts it, then make doctor")
			fmt.Fprintln(a.Out, "  3. see internal/pdf/README.md")
			return nil
		},
	}
	c.Flags().BoolVar(&apply, "apply", false, "write the files without asking")
	return c
}
