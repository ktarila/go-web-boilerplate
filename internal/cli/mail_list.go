package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/mail"
)

func mailListCmd(a *App) *cobra.Command {
	var in mail.Search
	c := &cobra.Command{
		Use:   "mail:list [--status failed]",
		Short: "List emails, newest first; never their text",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				page, err := p.Mail.List(cmd.Context(), a.Actor(), in)
				if err != nil {
					return err
				}
				rows := [][]string{}
				for _, e := range page.Items {
					rows = append(rows, []string{
						e.ID,
						e.To,
						e.Subject,
						e.Status,
						when(&e.CreatedAt),
						e.LastError,
					})
				}
				return a.page(
					page,
					[]string{"id", "to", "subject", "status", "created", ""},
					rows,
					page.Total,
					page.Page,
				)
			})
		},
	}
	c.Flags().StringVar(&in.Status, "status", "", "queued, sent or failed")
	c.Flags().IntVar(&in.Page, "page", 1, "which page")
	return c
}
