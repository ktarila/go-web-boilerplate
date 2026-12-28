package cli

import (
	"errors"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

// The standard preset: the cms preset without its website, for an application
// that people sign in to. Its edits are to the files as withoutTickets leaves them.

func init() { presets["standard"] = withoutWebsite }

func withoutWebsite(s *scaffold.Stage) error {
	if err := withoutTickets(s); err != nil {
		return err
	}
	return errors.Join(
		s.Remove(
			"db/migrations/00006_cms.sql",
			"db/queries/cms.sql",
			"frontend/e2e/website.spec.ts",
			"frontend/src/components/layout/Container.tsx",
			"frontend/src/components/layout/Shell.tsx",
			"frontend/src/components/layout/ThemeToggle.tsx",
			"frontend/src/components/ui/CardList.tsx", // only the list of web pages is made of cards
			"frontend/src/features/site",
			"frontend/src/features/website",
			"internal/cli/cms_seed.go",
			"internal/cms",
			"internal/server/api/cms.go",
			"internal/store/cms.sql.go",
		),
		s.Edit(websiteInGo...),
		s.Edit(websiteInReact...),
		s.Edit(websiteInTests...),
		s.Edit(websiteInWords...),
	)
}

var websiteInGo = []scaffold.Edit{
	{
		File: "internal/app/app.go",
		Old:  "\t\"github.com/ktarila/go-web-boilerplate/internal/cms\"\n",
	},
	{File: "internal/app/app.go", Old: "\tCMS      *cms.CMS\n"},
	{File: "internal/app/app.go", Old: "\t\tcms.Tables,\n"},
	{File: "internal/app/app.go", Old: "\ta.CMS = cms.New(db, a.Files)\n"},
	{File: "internal/server/api/api.go", Old: "\t\th.cmsRoutes(),\n"},
	{File: "internal/cli/app.go", Old: "\t\tcmsSeedCmd(a),\n"},
	{File: "internal/cli/app.go", Old: "\t{ID: \"cms\", Title: \"Website\"},\n"},
	{
		File: "internal/cli/db_seed.go",
		Old: `				if _, err := p.CMS.Seed(cmd.Context(), a.Actor()); err != nil {
					return err
				}
`,
	},
	{
		File: "internal/cli/db_seed.go",
		Old:  "\t{Email: \"editor@example.com\", Name: \"Chidi Okafor\", Roles: []domain.Role{domain.RoleEditor}},\n",
	},
	{
		File: "internal/domain/roles.go",
		Old:  "// the public website",
		New:  "// nothing yet: it is there for your own feature",
	},
	{
		File: "internal/web/web.go",
		Old:  "// robotsTxt keeps the app itself out of search engines; the public pages are welcome there.",
		New:  "// robotsTxt keeps the app itself out of search engines.",
	},
	{
		File: "internal/server/middleware/middleware.go",
		Old:  "// keeps everything but the public pages out of search engines.",
		New:  "// keeps the app out of search engines.",
	},
}

var websiteInReact = []scaffold.Edit{
	{
		File: "frontend/src/lib/roles.ts",
		Old:  "Writes and publishes the website.",
		New:  "Nothing of its own yet.",
	},
	{
		File: "frontend/src/routes/index.tsx",
		Old: `import { Shell } from '@/components/layout/Shell'
import { buttonClass } from '@/components/ui/Button'
import { SiteAnchor } from '@/features/site/Blocks'
import { SIGN_IN } from '@/features/site/site'
import { SitePage } from '@/features/site/SitePage'
`,
	},
	{
		File: "frontend/src/routes/index.tsx",
		Old: `const signIn = <SiteAnchor link={SIGN_IN} className={buttonClass()} />

/** Each area loads only when visited, so the public pages stay light. */`,
		New: "/** Each area loads only when visited, so signing in stays light. */",
	},
	{
		File: "frontend/src/routes/index.tsx",
		Old: `      {
        element: <Shell home="/" account={signIn} />,
        children: [
          // The website's own pages. Any other address is not found.
          { index: true, Component: SitePage },
          { path: '*', Component: SitePage },
        ],
      },
`,
		New: `      // Someone who is not signed in is sent on to the sign-in page.
      { index: true, element: <Navigate to="/app" replace /> },
      { path: '*', Component: NotFound },
`,
	},
	{
		File: "frontend/src/routes/index.tsx",
		Old: `          {
            element: <Shell home="/" />,
            children: [
              {
                path: 'preview/:id',
                ...page(async () => (await import('@/features/site/PreviewPage')).PreviewPage),
              },
            ],
          },
`,
	},
	{
		File: "frontend/src/routes/index.tsx",
		Old: `                  {
                    path: 'website',
                    ...page(
                      async () => (await import('@/features/website/WebsitePage')).WebsitePage,
                    ),
                  },
                  {
                    path: 'website/:id',
                    ...page(async () => (await import('@/features/website/PageEditor')).PageEditor),
                  },
`,
	},
	{File: "frontend/src/components/layout/menu.ts", Old: "  Globe,\n"},
	{
		File: "frontend/src/components/layout/menu.ts",
		Old:  "      { to: '/app/website', needs: 'listPages', label: 'Website', icon: Globe, bar: true },\n",
	},
	{
		File: "frontend/src/auth/me.ts",
		Old: `/**
 * Whether a visitor to a public page is signed in. Until the server has said, as
 * they were last. It is asked only in a browser that someone signed in with.
 */
export const useSignedIn = (): boolean => {
  const before = wasSignedIn()
  const me = useQuery({ ...session, enabled: before }).data
  return me === undefined ? before : me !== null
}

`,
	},
	{
		File: "frontend/src/auth/me.ts",
		Old:  "import { accessToken, refresh, wasSignedIn } from",
		New:  "import { accessToken, refresh } from",
	},
	{
		File: "frontend/src/styles/theme.css",
		Old: `The panel is the ink of the sidebar, the sign-in
   * page and the website's bands.`,
		New: `The panel is the ink of the sidebar and the
   * sign-in page.`,
	},
	{
		File: "frontend/src/components/editor/RichText.tsx",
		Old:  "memos, letters and the website.",
		New:  "memos and letters.",
	},
}

var websiteInTests = []scaffold.Edit{
	{
		File: "frontend/e2e/pages.spec.ts",
		Old:  "test('the public pages', async",
		New:  "test('the pages before signing in', async",
	},
	{
		File: "frontend/e2e/pages.spec.ts",
		Old:  "  for (const path of ['/', '/login', '/forgot-password']) {",
		New:  "  for (const path of ['/login', '/forgot-password']) {",
	},
	{
		File: "frontend/e2e/pages.spec.ts",
		Old: `  expect(wrong).toEqual([])
  await page.goto('/no-such-page')`,
		New: `  expect(wrong).toEqual([])
  await page.goto('/')
  await expect(page).toHaveURL(/\/login\?to=%2Fapp$/)
  await page.goto('/no-such-page')`,
	},
	{File: "frontend/e2e/pages.spec.ts", Old: "  '/app/website',\n"},
	{File: "frontend/e2e/pages.spec.ts", Old: "  ['editor', ['Website'], ['Users']],\n"},
	{
		File: "frontend/e2e/pages.spec.ts",
		Old:  "['member', ['Dashboard'], ['Website', 'Users']]",
		New:  "['member', ['Dashboard'], ['Users']]",
	},
}

var websiteInWords = []scaffold.Edit{
	{
		File: "frontend/src/auth/README.md",
		Old:  "`useMe()`, which returns the user, and `useSignedIn()` for the public pages",
		New:  "`useMe()`, which returns the user",
	},
	{
		File: "frontend/src/components/README.md",
		Old:  "the sidebar, the top bar, and the header of the public website",
		New:  "the sidebar, the top bar, and the menu",
	},
	{
		File: "frontend/src/features/README.md",
		Old:  "| `website/`                                          | editing the public website                               |\n",
	},
	{
		File: "frontend/src/features/README.md",
		Old:  "| `site/`                                             | the public website                                       |\n",
	},
	{
		File: "frontend/README.md",
		Old:  "the React app: the public website, the pages for signed-in users, and",
		New:  "the React app: the pages for signing in, the pages for signed-in users, and",
	},
	{
		File: "frontend/src/routes/README.md",
		Old: `which keeps the public website
small.`,
		New: `which keeps the sign-in page
small.`,
	},
	{
		File: "frontend/src/routes/README.md",
		Old: "There are four areas: the public website, the sign-in pages, the application (`/app`), and administration (`/admin`). An address that is not\n" +
			"listed is requested from the CMS, and a \"not found\" page is shown if the CMS has no such page.",
		New: "There are three areas: the sign-in pages, the application (`/app`), and administration (`/admin`). `/` leads to the application, or to the\n" +
			"sign-in page. A \"not found\" page is shown for an address that is not listed.",
	},
	{File: "internal/README.md", Old: "| `users` and `cms` |", New: "| `users` |"},
	{
		File: "AGENTS.md",
		Old:  "`func (c *CMS) Create(ctx, actor domain.Actor, in NewPage) (Page, error)`",
		New:  "`func (s *Users) Add(ctx, actor domain.Actor, in Account) (string, error)`",
	},
	{
		File: "AGENTS.md",
		Old:  "`internal/cms`, `internal/server/api/cms.go`, `frontend/src/features/website`",
		New:  "`internal/users`, `internal/server/api/users.go`, `frontend/src/features/admin/UsersPage.tsx`",
	},
	{
		File: "AGENTS.md",
		Old:  "| add a type of block to the website | `internal/cms/README.md` |\n",
	},
	{
		File: "AGENTS.md",
		Old:  "The pattern is `internal/cms`.",
		New:  "The pattern is `internal/users`.",
	},
	{File: "README.md", Old: "email, and a website editor.", New: "and email."},
	{File: "README.md", Old: "| `editor@example.com` | the website |\n"},
	{
		File: "README.md",
		Old:  "  cms/          the website and its editor, and a suitable place to start reading\n",
		New:  "  users/        accounts, roles, and signing in, and a suitable place to start reading\n",
	},
	{
		File: "docs/new-feature.md",
		Old:  "[`internal/cms`](../internal/cms) is a more suitable example to copy.",
		New:  "[`internal/users`](../internal/users) is a more suitable example to copy.",
	},
	{File: "docs/new-feature.md", Old: "00009_notices.sql", New: "00008_notices.sql"},
	{
		File: "docs/symfony-to-go.md",
		Old:  "A complete voter is in [`cms/voter.go`](../internal/cms/voter.go).",
		New:  "A complete voter is in [`users/voter.go`](../internal/users/voter.go).",
	},
}
