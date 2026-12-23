package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func versionCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		RunE: func(*cobra.Command, []string) error {
			if a.json {
				return a.JSON(map[string]string{"version": a.Version})
			}
			fmt.Fprintln(a.Out, a.Version)
			return nil
		},
	}
}
