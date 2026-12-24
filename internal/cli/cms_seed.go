package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func cmsSeedCmd(a *App) *cobra.Command {
	var reset bool
	cmd := &cobra.Command{
		Use:   "cms:seed",
		Short: "Add a first home page (published) and About page (draft), where missing",
		Long:  "Safe to repeat: it never changes a page that is there, so edits are kept. Run once on a new server.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				if reset {
					if err := p.CMS.ResetHome(cmd.Context(), a.Actor()); err != nil {
						return err
					}
					a.Success(
						"The home page and the header and footer links are the built-in ones again, and live.",
					)
					return nil
				}
				added, err := p.CMS.Seed(cmd.Context(), a.Actor())
				switch {
				case err != nil:
				case added:
					a.Success(
						"Added the missing pages: the home page is live, About is a draft. Edit them in the app, under Website.",
					)
				default:
					a.Success("The website has its pages already; nothing changed.")
				}
				return err
			})
		},
	}
	cmd.Flags().BoolVar(
		&reset,
		"reset-home",
		false,
		"Replace the home page and the header and footer links with the built-in ones, and publish them (other pages are kept)",
	)
	return cmd
}
