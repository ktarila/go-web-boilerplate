package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func workflowDumpCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "workflow:dump [NAME]",
		Short: "Print a workflow, or all of them, as a Mermaid diagram",
		Long: "Print a workflow's places and transitions as a Mermaid state diagram, for people to check.\n" +
			"Paste it into any Mermaid viewer, such as https://mermaid.live.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			var names []string
			for _, w := range app.Workflows() {
				names = append(names, w.String())
				if len(args) == 0 || args[0] == w.String() {
					_, _ = fmt.Fprintln(a.Out, w.Mermaid())
					if len(args) > 0 {
						return nil
					}
				}
			}
			if len(args) > 0 {
				return fmt.Errorf(
					"there is no workflow called %s; there are %s",
					args[0],
					strings.Join(names, ", "),
				)
			}
			return nil
		},
	}
}
