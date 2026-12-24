package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userListCmd(a *App) *cobra.Command {
	var in users.Search
	c := &cobra.Command{
		Use:   "user:list [--search TEXT] [--role ROLE]",
		Short: "List users",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				page, err := p.Users.List(cmd.Context(), a.Actor(), in)
				if err != nil {
					return err
				}
				rows := [][]string{}
				for _, u := range page.Items {
					rows = append(rows, []string{
						u.Name,
						u.Email,
						roleNames(u.Roles),
						activeWord(u.Active),
					})
				}
				return a.page(
					page,
					[]string{"name", "email", "roles", "state"},
					rows,
					page.Total,
					page.Page,
				)
			})
		},
	}
	c.Flags().StringVar(&in.Text, "search", "", "part of a name or email address")
	c.Flags().StringVar(&in.Role, "role", "", "only those with this role")
	c.Flags().IntVar(&in.Page, "page", 1, "which page")
	return c
}

func roleNames(roles []domain.Role) string {
	var names []string
	for _, r := range roles {
		names = append(names, string(r))
	}
	return strings.Join(names, ", ")
}

func activeWord(active bool) string {
	if active {
		return "active"
	}
	return "deactivated"
}

// page prints one page of a list.
func (a *App) page(v any, head []string, rows [][]string, total int64, n int) error {
	if a.json {
		return a.JSON(v)
	}
	a.Table(head, rows)
	if total > int64(len(rows)) {
		fmt.Fprintf(a.Out, "\nPage %d of %d\n", n, (total+domain.PageSize-1)/domain.PageSize)
	}
	return nil
}
