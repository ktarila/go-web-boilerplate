package tickets

import (
	"context"
	"strconv"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/exports"
)

// Exports offers the list as a spreadsheet. The rows come from List, so it
// holds what the page holds, and nothing the person may not see.
func (t *Tickets) Exports() []exports.Source {
	return []exports.Source{{Kind: "tickets", What: "tickets", Page: "/app/tickets",
		May: func(a domain.Actor) bool { return a.Is(domain.RoleMember) },
		Columns: []exports.Column{{Head: "Number", Width: 10}, {Head: "Title", Width: 50}, {Head: "Priority", Width: 10}, {Head: "Status", Width: 12},
			{Head: "Opened by", Width: 26}, {Head: "Assigned to", Width: 26}, {Head: "Opened", Width: 18}, {Head: "Updated", Width: 18}},
		Rows: func(ctx context.Context, actor domain.Actor, f exports.Filters, write exports.Write) error {
			return exports.Pages(write, func(p domain.Paging) (domain.Page[TicketSummary], error) {
				p.Sort = f["sort"]
				return t.List(ctx, actor, Search{Text: f["search"], Place: f["place"], Priority: f["priority"], Mine: f["mine"] == "true", Paging: p})
			}, func(s TicketSummary) []string {
				return []string{strconv.FormatInt(s.Number, 10), s.Title, string(s.Priority), s.Place, s.Author, s.Assignee,
					exports.Day(&s.CreatedAt), exports.Day(&s.UpdatedAt)}
			})
		}}}
}
