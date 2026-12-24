package cli

import (
	"encoding/csv"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

func auditExportCmd(a *App) *cobra.Command {
	var from, to string
	c := &cobra.Command{
		Use:     "audit:export [--from DAY] [--to DAY]",
		Short:   "Write the audit log as CSV, newest first",
		Example: "  app audit:export --from 2026-01-01 --to 2026-12-31 > audit.csv",
		RunE: func(cmd *cobra.Command, _ []string) error {
			var in audit.Search
			for _, d := range []struct {
				text string
				into **time.Time
				end  bool
			}{{from, &in.From, false}, {to, &in.To, true}} {
				if d.text == "" {
					continue
				}
				t, err := domain.ParseDay(d.text, d.end)
				if err != nil {
					return err
				}
				*d.into = &t
			}
			return a.with(cmd.Context(), func(p *app.App) error {
				out := csv.NewWriter(a.Out)
				_ = out.Write([]string{
					"when", "who", "impersonated by", "how", "did", "to", "id", "what",
				})
				if in.To == nil { // so that what happens meanwhile does not move the pages along
					now := time.Now()
					in.To = &now
				}
				for in.Page = 1; ; in.Page++ {
					page, err := p.Audit.Search(cmd.Context(), a.Actor(), in)
					if err != nil {
						return err
					}
					for _, e := range page.Items {
						_ = out.Write([]string{
							e.At.In(domain.Zone).Format(time.RFC3339),
							e.Actor,
							e.Impersonator,
							e.Source,
							e.Action,
							e.Subject,
							e.SubjectID,
							string(e.Changes),
						})
					}
					if len(page.Items) < page.Size {
						out.Flush()
						return out.Error()
					}
				}
			})
		},
	}
	c.Flags().StringVar(&from, "from", "", "from this day, such as 2026-01-01")
	c.Flags().StringVar(&to, "to", "", "up to and including this day")
	return c
}
