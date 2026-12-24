package users

import (
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/exports"
)

// Exports are the lists this module offers as spreadsheets: the users, for admins.
func (s *Users) Exports() []exports.Source {
	return []exports.Source{
		exports.List(
			exports.Source{
				Kind: "users",
				What: "users",
				Page: "/admin/users",
				May:  func(a domain.Actor) bool { return a.Is(domain.RoleAdmin) },
				Columns: []exports.Column{
					{Head: "Name", Width: 30},
					{Head: "Email", Width: 32},
					{Head: "Roles", Width: 36},
					{Head: "Active", Width: 8},
					{Head: "Last signed in", Width: 18},
				},
			},
			s.List,
			func(u User) []string {
				roles := make([]string, len(u.Roles))
				for i, r := range u.Roles {
					roles[i] = strings.ReplaceAll(string(r), "_", " ")
				}
				yes := "No"
				if u.Active {
					yes = "Yes"
				}
				return []string{
					u.Name,
					u.Email,
					strings.Join(roles, ", "),
					yes,
					exports.Day(u.LastSignInAt),
				}
			},
		),
	}
}
