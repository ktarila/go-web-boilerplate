package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
)

func jobListCmd(a *App) *cobra.Command {
	var in jobs.Search
	c := &cobra.Command{
		Use:   "job:list [--status failed]",
		Short: "List background jobs, newest first",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				page, err := p.Jobs.List(cmd.Context(), a.Actor(), in)
				if err != nil {
					return err
				}
				rows := [][]string{}
				for _, j := range page.Items {
					said := j.Note
					if j.LastError != "" {
						said = j.LastError
					}
					rows = append(rows, []string{j.ID, j.Kind, j.Status, when(&j.CreatedAt), said})
				}
				return a.page(
					page,
					[]string{"id", "kind", "status", "created", ""},
					rows,
					page.Total,
					page.Page,
				)
			})
		},
	}
	c.Flags().StringVar(&in.Status, "status", "", "queued, running, succeeded or failed")
	c.Flags().StringVar(&in.Kind, "kind", "", "only this kind")
	c.Flags().IntVar(&in.Page, "page", 1, "which page")
	return c
}
