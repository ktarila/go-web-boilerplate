package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/server"
)

func openapiDumpCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:     "openapi:dump [file]",
		Short:   "Print the API's description, or write it to a file",
		Example: "  app openapi:dump api/openapi.json",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			spec, err := server.OpenAPI()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				_, err = a.Out.Write(spec)
				return err
			}
			if err := os.WriteFile(args[0], spec, 0o644); err != nil {
				return err
			}
			a.Success("Wrote %s", args[0])
			return nil
		},
	}
}
