package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

// Not in mail_test.go, which Go would take for a test.
func mailTestCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "mail:test EMAIL",
		Short: "Send a test email",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				if err := p.Mail.SendTest(cmd.Context(), a.Actor(), args[0]); err != nil {
					return err
				}
				// Sent here, so that the answer is about email and not about
				// whether the server is running.
				if err := p.Mail.Flush(cmd.Context()); err != nil {
					return err
				}
				a.Success("Sent to %s", args[0])
				return nil
			})
		},
	}
}
