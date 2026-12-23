package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/live"
)

func livePingCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "live:ping",
		Short: "Send a test live update to everyone signed in",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				err := live.Ping(cmd.Context(), p.DB, a.Actor())
				if err == nil {
					a.Success("Sent; open browsers show \"Live updates are working\"")
				}
				return err
			})
		},
	}
}
