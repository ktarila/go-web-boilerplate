package users

import (
	"context"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/exports"
)

// Exports are the lists this module offers as spreadsheets: the users, for admins.
func (s *Users) Exports() []exports.Source {
	return []exports.Source{{Kind: "users", What: "users", Page: "/admin/users",
		May:     func(a domain.Actor) bool { return a.Is(domain.RoleAdmin) },
		Columns: []exports.Column{{Head: "Name", Width: 30}, {Head: "Email", Width: 32}, {Head: "Roles", Width: 36}, {Head: "Active", Width: 8}, {Head: "Last signed in", Width: 18}},
		Rows: func(ctx context.Context, actor domain.Actor, f exports.Filters, write exports.Write) error {
			var active *bool
			if f["active"] != "" {
				yes := f["active"] == "yes"
				active = &yes
			}
			return exports.Pages(write, func(p domain.Paging) (domain.Page[User], error) {
				p.Sort = f["sort"]
				return s.List(ctx, actor, Search{Text: f["search"], Role: f["role"], Active: active, Paging: p})
			}, func(u User) []string {
				roles := make([]string, len(u.Roles))
				for i, r := range u.Roles {
					roles[i] = strings.ReplaceAll(string(r), "_", " ")
				}
				yes := "No"
				if u.Active {
					yes = "Yes"
				}
				return []string{u.Name, u.Email, strings.Join(roles, ", "), yes, exports.Day(u.LastSignInAt)}
			})
		}}}
}
