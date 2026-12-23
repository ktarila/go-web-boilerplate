package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/doctor"
)

func doctorCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the database, file storage, email and other services",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			results := doctor.Check(cmd.Context(), cfg)
			if a.json {
				if err := a.JSON(results); err != nil {
					return err
				}
			} else {
				rows := [][]string{}
				for _, r := range results {
					rows = append(rows, []string{r.Name, string(r.Status), r.Detail})
				}
				a.Table([]string{"check", "status", "detail"}, rows)
			}
			if !doctor.Healthy(results) {
				return errors.New("some checks failed")
			}
			return nil
		},
	}
}
