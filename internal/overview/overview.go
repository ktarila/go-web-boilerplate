// Package overview counts what is in the app, for an administrator's first page.
package overview

import (
	"context"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Count is how many there are of something.
type Count struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// Day is how much was done on a day, by the audit log.
type Day struct {
	Day     string `json:"day"` // such as 2026-12-31, in domain.Zone
	Done    int64  `json:"done"`
	SignIns int64  `json:"signIns"`
}

// Overview is how the app is doing.
type Overview struct {
	ActiveUsers   int64   `json:"activeUsers"`
	InactiveUsers int64   `json:"inactiveUsers"`
	Roles         []Count `json:"roles"`  // of active users
	Jobs          []Count `json:"jobs"`   // by status
	Emails        []Count `json:"emails"` // by status
	Days          []Day   `json:"days"`   // the last fourteen, oldest first
}

// Get counts everything. Admins only.
func Get(ctx context.Context, db *postgres.DB, actor domain.Actor) (Overview, error) {
	o := Overview{Roles: []Count{}, Jobs: []Count{}, Emails: []Count{}, Days: []Day{}}
	if !actor.Is(domain.RoleAdmin) {
		return o, domain.ErrForbidden
	}
	err := db.Read(ctx, func(q *store.Queries) error {
		users, err := q.CountUsers(ctx)
		if err != nil {
			return err
		}
		o.ActiveUsers, o.InactiveUsers = users.Active, users.Inactive
		roles, err := q.CountRoles(ctx)
		if err != nil {
			return err
		}
		for _, r := range roles {
			o.Roles = append(o.Roles, Count(r))
		}
		jobs, err := q.CountJobs(ctx)
		if err != nil {
			return err
		}
		for _, r := range jobs {
			o.Jobs = append(o.Jobs, Count(r))
		}
		emails, err := q.CountEmails(ctx)
		if err != nil {
			return err
		}
		for _, r := range emails {
			o.Emails = append(o.Emails, Count(r))
		}
		days, err := q.CountDays(ctx, domain.Zone.String())
		for _, r := range days {
			o.Days = append(o.Days, Day(r))
		}
		return err
	})
	return o, err
}
