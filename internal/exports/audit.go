package exports

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// batch is how many rows of the log are read at a time.
const batch = 2000

// audit is the audit log as a source: admins only. It is read newest first,
// from the last row read, so a very large one takes time but not much memory.
func (e *Exports) audit() Source {
	admin := func(a domain.Actor) bool { return a.Is(domain.RoleAdmin) }
	return Source{
		Kind:    "audit-log",
		What:    "audit log",
		Page:    "/admin/audit",
		May:     admin,
		Filters: domain.FiltersOf[audit.Search](),
		Columns: []Column{
			{"When", 20},
			{"Who", 26},
			{"Acting as", 22},
			{"From", 10},
			{"IP address", 18},
			{"What", 16},
			{"About", 18},
			{"Record", 38},
			{"Name", 26},
			{"Changes", 80},
		},
		Rows: func(ctx context.Context, actor domain.Actor, f Filters, write Write) error {
			if !admin(actor) {
				return domain.ErrForbidden
			}
			in := domain.ReadFilters[audit.Search](f)
			search := strings.TrimSpace(in.Text)
			var total int64
			if err := e.db.Read(ctx, func(q *store.Queries) (err error) {
				total, err = q.CountAuditFor(ctx, store.CountAuditForParams{
					Subject:   in.Subject,
					SubjectID: in.SubjectID,
					FromTime:  in.From,
					ToTime:    in.To,
					Search:    search,
				})
				return err
			}); err != nil {
				return err
			}
			before := int64(math.MaxInt64)
			for {
				var rows []store.ExportAuditRow
				if err := e.db.Read(ctx, func(q *store.Queries) (err error) {
					// In a loop: each turn is the next of many pages.
					rows, err = q.ExportAudit(ctx, store.ExportAuditParams{
						Before:    before,
						Subject:   in.Subject,
						SubjectID: in.SubjectID,
						FromTime:  in.From,
						ToTime:    in.To,
						Search:    search,
						Lim:       batch,
					})
					return err
				}); err != nil {
					return err
				}
				if len(rows) == 0 {
					return nil
				}
				for _, r := range rows {
					who, as := r.Actor, ""
					if r.Impersonator != "" { // the admin, acting as someone
						who, as = r.Impersonator, r.Actor
					}
					if err := write(
						int(total),
						r.At.In(domain.Zone).Format("2006-01-02 15:04:05"),
						who,
						as,
						r.Source,
						r.Ip,
						r.Action,
						r.Subject,
						r.SubjectID,
						r.SubjectName,
						say(r.Changes),
					); err != nil {
						return err
					}
					before = r.ID
				}
			}
		},
	}
}

// say puts what changed in words: "email: a@x → b@x", one to a line.
func say(changes json.RawMessage) string {
	var m map[string]json.RawMessage
	if json.Unmarshal(changes, &m) != nil || len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var lines []string
	for _, k := range keys {
		var pair []json.RawMessage
		if json.Unmarshal(m[k], &pair) == nil && len(pair) == 2 {
			lines = append(lines, k+": "+plain(pair[0])+" → "+plain(pair[1]))
		} else {
			lines = append(lines, k+": "+plain(m[k]))
		}
	}
	return strings.Join(lines, "\n")
}

func plain(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	if string(raw) == "null" {
		return "—"
	}
	return string(raw)
}
