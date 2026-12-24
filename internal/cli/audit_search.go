package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/audit"
)

func auditSearchCmd(a *App) *cobra.Command {
	var in audit.Search
	c := &cobra.Command{
		Use:   "audit:search [TEXT]",
		Short: "Search the audit log, newest first",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				in.Text = args[0]
			}
			return a.with(cmd.Context(), func(p *app.App) error {
				page, err := p.Audit.Search(cmd.Context(), a.Actor(), in)
				if err != nil {
					return err
				}
				rows := [][]string{}
				for _, e := range page.Items {
					rows = append(rows, []string{
						when(&e.At),
						auditActor(e),
						e.Action,
						e.Subject,
						e.SubjectID,
						string(e.Changes),
					})
				}
				return a.page(
					page,
					[]string{"when", "who", "did", "to", "id", "what"},
					rows,
					page.Total,
					page.Page,
				)
			})
		},
	}
	c.Flags().StringVar(&in.Subject, "subject", "", "only this table, such as users")
	c.Flags().IntVar(&in.Page, "page", 1, "which page")
	return c
}

// auditActor names both people when one was impersonating the other.
func auditActor(e audit.Entry) string {
	if e.Impersonator != "" {
		return e.Impersonator + " as " + e.Actor
	}
	if e.Source == "cli" {
		return e.Actor + " (command line)"
	}
	return e.Actor
}
