package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

func socialAddCmd(a *App) *cobra.Command {
	var apply bool
	c := &cobra.Command{
		Use:   "social:add",
		Short: "Add social logins: Google and Microsoft, and the page that sets them up",
		Long: "Adds internal/social, internal/vault, which encrypts their secrets in the database, and a\n" +
			"page on which an admin enters the keys of each provider and turns it on. All are off until then.\n" +
			"It shows every change first, and writes them if you agree. It never applies the migration.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			written, err := a.generate(apply, func(s *scaffold.Stage) error {
				return s.SocialLogins(cmd.Context())
			})
			if err != nil || !written {
				return err
			}
			a.Success("Social logins are added.")
			a.Next(
				"add APP_ENCRYPTION_KEY to your .env, as .env.example has it: "+
					"the app does not start without it",
				"make migrate, then make check and make e2e",
				"turn a provider on at /admin/social: see internal/social/README.md",
			)
			return nil
		},
	}
	c.Flags().BoolVar(&apply, "apply", false, "write the files without asking")
	return c
}
