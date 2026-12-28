package cli

import (
	_ "embed"
	"errors"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

// The cms preset: this application without its example, the tickets. Making a
// clone your own deletes this file, whichever preset it was made with.
//
// Each edit has to fit the file exactly, so changing a file named here can
// break the preset. TestTheCMSPresetFits says so, and which edit it was.

func init() { presets["cms"] = withoutTickets }

//go:embed project_init_cms/Shortcuts.tsx
var shortcuts string

func withoutTickets(s *scaffold.Stage) error {
	return errors.Join(
		s.Remove(
			"db/migrations/00009_tickets.sql",
			"db/queries/tickets.sql",
			"frontend/e2e/tickets.spec.ts",
			"frontend/src/components/ui/SearchSelect.tsx", // only a ticket's page searches as you type
			"frontend/src/features/tickets",
			"internal/cli/db_seed_tickets.go",
			"internal/server/api/options.go",
			"internal/server/api/tickets.go",
			"internal/store/tickets.sql.go",
			"internal/tickets",
		),
		s.Create("frontend/src/features/app/Shortcuts.tsx", shortcuts),
		s.Edit(ticketsInGo...),
		s.Edit(ticketsInReact...),
		s.Edit(ticketsInTests...),
		s.Edit(ticketsInWords...),
		s.Cut("docs/new-feature.md", "\n## Removing the example\n", ""),
	)
}

var ticketsInGo = []scaffold.Edit{
	{
		File: "internal/app/app.go",
		Old:  "\t\"github.com/ktarila/go-web-boilerplate/internal/tickets\"\n",
	},
	{File: "internal/app/app.go", Old: "\tTickets *tickets.Tickets\n"},
	{File: "internal/app/app.go", Old: "\t\ttickets.Tables,\n"},
	{File: "internal/app/app.go", Old: "[]workflow.Any{tickets.Flow()}", New: "[]workflow.Any{}"},
	{File: "internal/app/app.go", Old: "\ta.Tickets = tickets.New(db, a.Notify)\n"},
	{File: "internal/app/app.go", Old: "\t\ttickets.Settings,\n"},
	{File: "internal/app/app.go", Old: "\ta.Exports.Add(a.Tickets.Exports()...)\n"},
	{File: "internal/app/app.go", Old: "\ta.Tickets.RegisterJobs(a.Jobs)\n"},
	{File: "internal/server/api/api.go", Old: "\t\th.ticketRoutes(),\n"},
	{
		File: "internal/cli/db_seed.go",
		Old:  "\t{Email: \"agent@example.com\", Name: \"Halima Garba\", Roles: []domain.Role{domain.RoleAgent}},\n",
	},
	{
		File: "internal/cli/db_seed.go",
		Old: `				if err := seedTickets(cmd.Context(), a.Actor(), p); err != nil {
					return err
				}
`,
	},
	{
		File: "internal/cli/db_seed.go",
		Old:  "one person for each role: the fixtures",
		New:  "the people to sign in as: the fixtures",
	},
	{
		File: "internal/domain/roles.go",
		Old:  "// answers tickets",
		New:  "// nothing yet: it is there for your own feature",
	},
	{
		File: "internal/domain/roles.go",
		Old:  "// opens tickets",
		New:  "// what every account with a role may do",
	},
}

var ticketsInReact = []scaffold.Edit{
	{
		File: "frontend/src/features/app/TodayPage.tsx",
		Old:  "import { TicketsToday } from '@/features/tickets/TicketsToday'\n",
	},
	{
		File: "frontend/src/features/app/TodayPage.tsx",
		Old:  "import { greeting, today } from '@/lib/date'\n",
		New:  "import { greeting, today } from '@/lib/date'\nimport { Shortcuts } from './Shortcuts'\n",
	},
	{
		File: "frontend/src/features/app/TodayPage.tsx",
		Old:  "import { Can } from",
		New:  "import { useCan } from",
	},
	{
		File: "frontend/src/features/app/TodayPage.tsx",
		Old: `      <Can op="countTickets">
        <TicketsToday />
      </Can>
      <Can op="getOverview">
        <AdminToday />
      </Can>
`,
		New: "      {overview ? <AdminToday /> : <Shortcuts />}\n",
	},
	{
		File: "frontend/src/features/app/TodayPage.tsx",
		Old:  "  const me = useMe()\n",
		New:  "  const me = useMe()\n  const overview = useCan('getOverview')\n",
	},
	{
		File: "frontend/src/routes/index.tsx",
		Old: `                  {
                    path: 'tickets',
                    ...page(
                      async () => (await import('@/features/tickets/TicketsPage')).TicketsPage,
                    ),
                  },
                  {
                    path: 'tickets/:id',
                    ...page(async () => (await import('@/features/tickets/TicketPage')).TicketPage),
                  },
`,
	},
	{File: "frontend/src/components/layout/menu.ts", Old: "  MessagesSquare,\n"},
	{
		File: "frontend/src/components/layout/menu.ts",
		Old: `      {
        to: '/app/tickets',
        needs: 'listTickets',
        label: 'Tickets',
        icon: MessagesSquare,
        bar: true,
      },
`,
	},
	{File: "frontend/src/components/ui/Exports.tsx", Old: "  tickets: 'tickets',\n"},
	{File: "frontend/src/features/admin/SettingsPage.tsx", Old: "  MessagesSquare,\n"},
	{
		File: "frontend/src/features/admin/SettingsPage.tsx",
		Old:  "  Tickets: { icon: MessagesSquare, about: 'How the support desk works.' },\n",
	},
	{
		File: "frontend/src/live/live.ts",
		Old: `      // A ticket's page shows its replies, which are a table of their own.
      if (topics.has('ticket_replies'))
        void queryClient.invalidateQueries({ queryKey: ['tickets'] })
`,
	},
	{
		File: "frontend/src/lib/roles.ts",
		Old:  "Answers everyone’s tickets.",
		New:  "Nothing of its own yet.",
	},
	{
		File: "frontend/src/lib/roles.ts",
		Old:  "Opens tickets and sees their own.",
		New:  "Signs in, and uses what is open to everyone.",
	},
}

var ticketsInTests = []scaffold.Edit{
	{File: "internal/arch_test.go", Old: `[]string{"users", "tickets"}`, New: `[]string{"users"}`},
	{File: "internal/arch_test.go", Old: "\t\t{\"internal/tickets\", \"internal/users\", true},\n"},
	{
		File: "internal/arch_test.go",
		Old:  "\t\t{\"internal/users\", \"internal/tickets\", false},\n",
	},
	{
		File: "internal/exports/exports_test.go",
		Old:  `[]string{"users", "tickets"}`,
		New:  `[]string{"users", "audit-log"}`,
	},
	{
		File: "internal/settings/settings_test.go",
		Old:  "\t\t\"tickets.close_after_days\": {`0`, `91`, `\"7\"`},\n",
	},
	{File: "frontend/e2e/pages.spec.ts", Old: "'/app', '/app/tickets',", New: "'/app',"},
	{File: "frontend/e2e/pages.spec.ts", Old: "['Tickets', 'Website']", New: "['Website']"},
	{File: "frontend/e2e/pages.spec.ts", Old: "  ['agent', ['Tickets'], ['Website', 'Users']],\n"},
	{
		File: "frontend/e2e/pages.spec.ts",
		Old:  "['member', ['Tickets'],",
		New:  "['member', ['Dashboard'],",
	},
}

var ticketsInWords = []scaffold.Edit{
	// The website a new database starts with.
	{
		File: "internal/cms/seed.go",
		Old:  "background jobs, a website editor and an example feature.",
		New:  "background jobs, live updates and a website editor.",
	},
	{
		File: "internal/cms/seed.go",
		Old:  "The example feature is a support desk. Follow a ticket through the code and you have seen every part.",
		New:  "Follow one through the code and you have seen every part.",
	},
	{
		File: "internal/cms/seed.go",
		Old:  "saves the ticket and the job to announce it in one transaction.",
		New:  "saves the change and any job that follows from it in one transaction.",
	},
	{
		File: "internal/cms/seed.go",
		Old:  "The job tells the agents. If the worker",
		New:  "It makes the spreadsheet, or sends the email. If the worker",
	},
	{
		File: "internal/cms/seed.go",
		Old: `						{
							Question: "How do I remove the example?",
							Answer:   "docs/new-feature.md lists the files that make up the support desk. Delete them when you no longer need it.",
						},
`,
	},
	{
		File: "internal/cms/seed.go",
		Old:  "Sign in with one of the sample accounts, open a ticket as a member and answer it as an agent.",
		New:  "Sign in with one of the sample accounts, and change this page as an editor.",
	},

	// The guides.
	{
		File: "AGENTS.md",
		Old:  "`func (t *Tickets) Open(ctx, actor domain.Actor, in NewTicket) (Ticket, error)`",
		New:  "`func (c *CMS) Create(ctx, actor domain.Actor, in NewPage) (Page, error)`",
	},
	{
		File: "AGENTS.md",
		Old:  "`internal/tickets`, `internal/server/api/tickets.go`, `frontend/src/features/tickets`",
		New:  "`internal/cms`, `internal/server/api/cms.go`, `frontend/src/features/website`",
	},
	{
		File: "AGENTS.md",
		Old:  "build one step by step, or remove the example",
		New:  "build one step by step",
	},
	{File: "AGENTS.md", Old: "`internal/tickets/jobs.go`", New: "`internal/exports/jobs.go`"},
	{
		File: "AGENTS.md",
		Old:  "`internal/tickets/workflow.go`",
		New:  "`internal/workflow/README.md`",
	},
	{
		File: "AGENTS.md",
		Old:  "The pattern is `internal/tickets`.",
		New:  "The pattern is `internal/cms`.",
	},
	{File: "README.md", Old: "| `agent@example.com` | answering tickets |\n"},
	{
		File: "README.md",
		Old:  "| opening tickets |",
		New:  "| the dashboard, and their own account |",
	},
	{
		File: "README.md",
		Old:  "  tickets/      the example feature, and a suitable place to start reading\n",
		New:  "  cms/          the website and its editor, and a suitable place to start reading\n",
	},
	{
		File: "README.md",
		Old:  "from the table to the page, and\n  how to remove the example.",
		New:  "from the table to the page.",
	},
	{
		File: "docs/new-feature.md",
		Old:  "[`internal/tickets`](../internal/tickets) is a more suitable example to copy.",
		New:  "[`internal/cms`](../internal/cms) is a more suitable example to copy.",
	},
	{File: "docs/new-feature.md", Old: "00010_notices.sql", New: "00009_notices.sql"},
	{
		File: "docs/new-feature.md",
		Old:  "users.Tables, tickets.Tables, notices.Tables",
		New:  "users.Tables, notices.Tables",
	},
	{
		File: "docs/new-feature.md",
		Old:  `{"users", "tickets", "notices"}`,
		New:  `{"users", "notices"}`,
	},
	{
		File: "docs/symfony-to-go.md",
		Old:  "and the main differences between them.\n",
		New: "and the main differences between them.\n" +
			"The examples are from a support desk, in which a member opens a ticket and an agent answers it. It is not part\n" +
			"of this project.\n",
	},
	{
		File: "docs/symfony-to-go.md",
		Old:  "The complete voter is in [`tickets/voter.go`](../internal/tickets/voter.go).",
		New:  "A complete voter is in [`cms/voter.go`](../internal/cms/voter.go).",
	},
	{
		File: "internal/README.md",
		Old:  "`tickets` (the example), `users`, and `cms`",
		New:  "`users` and `cms`",
	},
	{
		File: "internal/jobs/README.md",
		Old: "For example, `announce` in [`tickets/jobs.go`](../tickets/jobs.go) first\n" +
			"marks the ticket as announced, and stops if the ticket was already marked.",
		New: "For example, it can first mark the record as\n" +
			"done, and stop if the record was already marked.",
	},
	{
		File: "internal/workflow/README.md",
		Old:  "workflow.New[store.Ticket](\n\t\"ticket\",\n\tOpened,",
		New:  "workflow.New[store.Invoice](\n\t\"invoice\",\n\tSent,",
	},
	{
		File: "internal/workflow/README.md",
		Old:  "{Opened, Answered, Closed}",
		New:  "{Sent, Late, Paid}",
	},
	{
		File: "internal/workflow/README.md",
		Old:  "\t\tName:  \"close\",\n\t\tLabel: \"Close\",\n\t\tFrom:  []workflow.Place{Opened, Answered},\n\t\tTo:    Closed,",
		New:  "\t\tName:  \"pay\",\n\t\tLabel: \"Mark as paid\",\n\t\tFrom:  []workflow.Place{Sent, Late},\n\t\tTo:    Paid,",
	},
	{File: "internal/workflow/README.md", Old: `w.Guard("close", …)`, New: `w.Guard("pay", …)`},
	{
		File: "internal/workflow/README.md",
		Old:  "as a reply answers a ticket,",
		New:  "as a payment settles an invoice,",
	},
	{
		File: "internal/workflow/README.md",
		Old:  "follow [`tickets/workflow.go`](../tickets/workflow.go), in which the guards call the voter so that each rule\nis defined once,",
		New:  "write a function that returns it, in the module it belongs to. Let the guards call the voter, so that each rule\nis defined once,",
	},
	{
		File: "frontend/src/features/README.md",
		Old:  "| `tickets/`                                          | **the example feature**, with a list, a page, and a form |\n",
	},
	{
		File: "db/migrations/00007_notifications_and_exports.sql",
		Old:  "such as /app/tickets/…",
		New:  "such as /admin/users",
	},
	{
		File: "db/migrations/00007_notifications_and_exports.sql",
		Old:  "what is exported: tickets, users, audit-log",
		New:  "what is exported: users, audit-log",
	},
}
