package scaffold

import (
	"context"
	"io/fs"
	"strings"
)

// SocialLogins adds signing in with Google and Microsoft to the copy: internal/social,
// internal/vault, which encrypts their secrets, and the pages. The code is generated
// and compiled before it returns.
func (s *Stage) SocialLogins(ctx context.Context) error {
	if err := s.Ready(); err != nil {
		return err
	}
	if err := s.writeSocialLogins(); err != nil {
		return err
	}
	for _, step := range []func(context.Context) error{s.SQLC, s.Format, s.OpenAPI, s.Check} {
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

// writeSocialLogins copies templates/social, whose files are where they go in the
// project, all but the migration, which is numbered.
func (s *Stage) writeSocialLogins() error {
	module, err := s.module()
	if err != nil {
		return err
	}
	const root = "templates/social/"
	err = fs.WalkDir(
		templateFS,
		"templates/social",
		func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			text, err := templateFS.ReadFile(path)
			if err != nil {
				return err
			}
			name := strings.TrimSuffix(strings.TrimPrefix(path, root), ".tmpl")
			if name == "migration.sql" {
				if name, err = s.nextMigration("social_logins"); err != nil {
					return err
				}
			}
			// Not run as a template: only the module's name changes.
			return s.Create(name, strings.ReplaceAll(string(text), "[[.Module]]", module))
		},
	)
	if err != nil {
		return err
	}
	return s.Edit(socialEdits(module)...)
}

func socialEdits(module string) []Edit {
	const (
		app     = "internal/app/app.go"
		conf    = "internal/config/config.go"
		confs   = "internal/config/config_test.go"
		pages   = "frontend/src/routes/index.tsx"
		menu    = "frontend/src/components/layout/menu.ts"
		signIn  = "frontend/src/features/sign-in/SignInPage.tsx"
		account = "frontend/src/features/account/AccountPage.tsx"
		theme   = "frontend/src/styles/theme.css"
		dev     = "development-only-not-an-encryption-key-development-only"
	)
	pkg := func(name string) string { return "\t\"" + module + "/internal/" + name + "\"\n" }
	// The ends of lines: gofmt moves what comes before, when a longer name joins them.
	after := func(file, old, add string) Edit { return Edit{file, old, old + add} }
	before := func(file, old, add string) Edit { return Edit{file, old, add + old} }
	above := func(file, mark, line string) Edit {
		mark = "// make feature adds " + mark + " above this line."
		return Edit{file, mark, line + "\n" + mark}
	}
	return []Edit{
		after(app, pkg("settings"), pkg("social")),
		after(app, pkg("users"), pkg("vault")),
		after(app, " *settings.Settings\n", "\tSocial *social.Social\n"),
		above(app, "tables", "social.Tables,"),
		{
			app,
			"\tdb, err := postgres.Open(ctx, cfg.DatabaseURL)\n",
			"\tsecrets, err := vault.New(cfg.EncryptionKey)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n" +
				"\tdb, err := postgres.Open(ctx, cfg.DatabaseURL)\n",
		},
		above(
			app,
			"a module",
			"a.Social = social.New(social.Deps{\n\t\tDB: db,\n\t\tUsers: a.Users,\n\t\tVault: secrets,\n"+
				"\t\tBaseURL: cfg.BaseURL,\n\t})",
		),
		above("internal/server/api/api.go", "routes", "h.socialRoutes(),"),
		above("internal/arch_test.go", "a name", "\"social\","),

		after(
			conf,
			" string // signs access tokens\n",
			"\tEncryptionKey string // for secrets kept in the database: internal/vault\n",
		),
		after(
			conf,
			"const DevSecret = \"development-only-not-a-secret-development-only\"\n",
			"\n// DevEncryptionKey is the key in .env.example, which everyone can read.\n"+
				"const DevEncryptionKey = \""+dev+"\"\n",
		),
		after(
			conf,
			" env(\"APP_SECRET\", \"\"),\n",
			"\t\tEncryptionKey: env(\"APP_ENCRYPTION_KEY\", \"\"),\n",
		),
		before(conf, "\tif len(problems) > 0 {\n", `	if len(c.EncryptionKey) < 32 || (c.IsProd() && c.EncryptionKey == DevEncryptionKey) {
		check(
			errors.New(
				"APP_ENCRYPTION_KEY must be at least 32 random characters of your own; make one with: openssl rand -base64 48",
			),
		)
	}
`),
		after(
			confs,
			"\"0123456789012345678901234567890123456789\",\n",
			"\t\"APP_ENCRYPTION_KEY\": \"9876543210987654321098765432109876543210\",\n",
		),
		after(
			confs,
			"{\"APP_SECRET\": DevSecret}, // the one in .env.example\n",
			"\t\t\"APP_ENCRYPTION_KEY must be\": {\"APP_ENCRYPTION_KEY\": DevEncryptionKey},\n",
		),
		after(
			"internal/apptest/apptest.go",
			"config.DevSecret,\n",
			"\t\tEncryptionKey: config.DevEncryptionKey,\n",
		),
		after(
			".env.example",
			"APP_SECRET=development-only-not-a-secret-development-only\n",
			"\n# Encrypts the secrets kept in the database, such as those of the social logins. In\n"+
				"# production, use your own, and keep a copy: without it, they have to be entered again.\n"+
				"APP_ENCRYPTION_KEY="+dev+"\n",
		),
		after(
			"deploy/compose.app.yml",
			"    APP_SECRET: development-only-not-a-secret-development-only\n",
			"    APP_ENCRYPTION_KEY: "+dev+"\n",
		),
		after(
			"frontend/playwright.config.ts",
			"  APP_SECRET: 'only-for-the-browser-tests-not-a-secret',\n",
			"  APP_ENCRYPTION_KEY: 'only-for-the-browser-tests-not-a-key',\n",
		),

		before(pages, "                  {\n                    path: 'jobs',\n", `                  {
                    path: 'social',
                    ...page(async () => (await import('@/features/admin/SocialPage')).SocialPage),
                  },
`),
		before(menu, "  ListChecks,\n", "  KeyRound,\n"),
		before(
			menu,
			"      { to: '/admin/jobs',",
			"      { to: '/admin/social', needs: 'listSocialProviders', label: 'Social logins', icon: KeyRound },\n",
		),
		// What Google and Microsoft say their buttons look like. No line that is looked for
		// has a colour or a size in it, as those are changed when a project is rebranded.
		before(theme, "@theme inline {\n", `/* The buttons of Google and Microsoft, whose rules these are: not to be rebranded. */
:root {
  --c-google: #ffffff;
  --c-google-line: #747775;
  --c-google-text: #1f1f1f;
  --c-microsoft: #ffffff;
  --c-microsoft-line: #8c8c8c;
  --c-microsoft-text: #5e5e5e;
}

.dark {
  --c-google: #131314;
  --c-google-line: #8e918f;
  --c-google-text: #e3e3e3;
  --c-microsoft: #2f2f2f;
  --c-microsoft-line: #2f2f2f;
  --c-microsoft-text: #ffffff;
}

`),
		after(theme, "  --color-on-ink: var(--c-on-ink);\n", `
  --color-google: var(--c-google);
  --color-google-line: var(--c-google-line);
  --color-google-text: var(--c-google-text);
  --color-microsoft: var(--c-microsoft);
  --color-microsoft-line: var(--c-microsoft-line);
  --color-microsoft-text: var(--c-microsoft-text);
  --font-google: 'Google Sans', 'Instrument Sans Variable', sans-serif;
  --font-microsoft: 'Segoe UI', 'Instrument Sans Variable', sans-serif;
`),
		before(theme, "@layer base {\n", `/* Downloaded only where a button is in it. */
@font-face {
  font-family: 'Google Sans';
  font-weight: 500;
  font-display: swap;
  src: url('../features/sign-in/brands/google-sans.woff2') format('woff2');
}

`),
		after(
			signIn,
			"import { SignInTitle } from './SignInLayout'\n",
			"import { SocialRefusal, SocialSignIn } from './SocialSignIn'\n",
		),
		after(
			signIn,
			"      <SignInTitle title=\"Sign in\" />\n",
			"      {!signIn.error && <SocialRefusal />}\n",
		),
		after(signIn, "      </form>\n", "      <SocialSignIn to={to} />\n"),
		after(
			account,
			"import { ProfileCard } from './ProfileCard'\n",
			"import { SocialLinks } from './SocialLinks'\n",
		),
		after(account, "        </Card>\n      </div>\n", "      <SocialLinks />\n"),
		before("frontend/e2e/pages.spec.ts", "  '/admin/connections',\n", "  '/admin/social',\n"),

		{
			"internal/README.md",
			"`auth` (tokens and passwords), and `limit` |",
			"`auth` (tokens and passwords), `social` (Google and Microsoft), `vault` (encryption), and `limit` |",
		},
		{
			"internal/users/README.md",
			"| `password.go` |",
			"| `outside.go` | making an account and signing in for [`social`](../social/README.md), without a password |\n" +
				"| `password.go` |",
		},
		{
			"internal/users/README.md",
			"Public registration is not included.",
			"Public registration is not included, but an administrator can let a [social login](../social/README.md) create accounts.",
		},
		{
			"internal/settings/README.md",
			"Addresses, passwords, and keys belong in the [configuration](../config).",
			"Addresses, passwords, and keys belong in the [configuration](../config). The keys of the social logins are the\n" +
				"exception: they are encrypted by [`vault`](../vault/README.md).",
		},
		before(
			"AGENTS.md",
			"| run something in the background |",
			"| add a social login, or change how one is matched to an account | `internal/social/README.md` |\n"+
				"| keep a secret in the database | `internal/vault/README.md` |\n",
		),
	}
}
