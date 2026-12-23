package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/tickets"
	"github.com/ktarila/go-web-boilerplate/internal/workflow"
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
			for _, w := range allWorkflows() {
				names = append(names, w.Name)
				if len(args) == 0 || args[0] == w.Name {
					_, _ = fmt.Fprintln(a.Out, w.Mermaid())
					if len(args) > 0 {
						return nil
					}
				}
			}
			if len(args) > 0 {
				return fmt.Errorf("there is no workflow called %s; there are %s", args[0], strings.Join(names, ", "))
			}
			return nil
		},
	}
}

// allWorkflows is every workflow in the app. Add a module's here.
func allWorkflows() []*workflow.Workflow {
	return []*workflow.Workflow{tickets.Flow(authz.NewDecider())}
}
