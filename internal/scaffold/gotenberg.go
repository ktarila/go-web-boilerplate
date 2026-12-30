package scaffold

import (
	"context"
	"strings"
)

// Gotenberg adds the service that prints PDFs to the copy, and internal/pdf, which
// uses it. The code is compiled before it returns.
func (s *Stage) Gotenberg(ctx context.Context) error {
	if err := s.writeGotenberg(); err != nil {
		return err
	}
	if err := s.Format(ctx); err != nil {
		return err
	}
	s.step("Compiling")
	return s.run(ctx, ".", "go", "vet", "./...")
}

func (s *Stage) writeGotenberg() error {
	module, err := s.module()
	if err != nil {
		return err
	}
	for _, name := range []string{
		"pdf.go",
		"pdf_test.go",
		"base.html",
		"footer.html",
		"README.md",
	} {
		text, err := templateFS.ReadFile("templates/gotenberg/" + name + ".tmpl")
		if err != nil {
			return err
		}
		// Not run as a template: only the module's name changes.
		code := strings.ReplaceAll(string(text), "[[.Module]]", module)
		if err := s.Create("internal/pdf/"+name, code); err != nil {
			return err
		}
	}
	return s.Edit(gotenbergEdits(module)...)
}

func gotenbergEdits(module string) []Edit {
	const (
		app     = "internal/app/app.go"
		conf    = "internal/config/config.go"
		doctor  = "internal/doctor/doctor.go"
		compose = "deploy/compose.yml"
	)
	pkg := func(name string) string { return "\t\"" + module + "/internal/" + name + "\"\n" }
	// The ends of lines: gofmt moves what comes before, when a longer name joins them.
	after := func(file, old, add string) Edit { return Edit{file, old, old + add} }
	return []Edit{
		after(app, pkg("notify"), pkg("pdf")),
		after(app, " *notify.Notifier\n", "\tPDF *pdf.Printer\n"),
		after(
			app,
			" notify.New(db, cfg.BaseURL),\n",
			"\t\tPDF: pdf.New(cfg.GotenbergURL),\n",
		),

		after(
			conf,
			" string // signs access tokens\n",
			"\tGotenbergURL string // prints PDFs; no trailing slash, and empty to go without\n",
		),
		after(
			conf,
			" env(\"APP_SECRET\", \"\"),\n",
			"\t\tGotenbergURL: strings.TrimRight(env(\"APP_GOTENBERG_URL\", \"\"), \"/\"),\n",
		),

		{doctor, pkg("postgres"), pkg("pdf") + pkg("postgres")},
		after(doctor, "\t\t{\"Email\", email},\n", "\t\t{\"PDFs\", pdfs},\n"),
		{doctor, "// email says hello", `func pdfs(ctx context.Context, cfg *config.Config) (string, error) {
	err := pdf.New(cfg.GotenbergURL).Check(ctx)
	if errors.Is(err, pdf.ErrOff) {
		return "", errOff
	}
	return "Gotenberg answered", err
}

// email says hello`},

		{compose, "\nvolumes:\n  postgres:\n", `
  # Prints PDFs from HTML, for internal/pdf. It runs no scripts and fetches nothing.
  gotenberg:
    image: gotenberg/gotenberg:9.17.1-chromium
    ports: ["127.0.0.1:3040:3000"]
    environment:
      CHROMIUM_DISABLE_JAVASCRIPT: "true"
      OUTBOUND_DENY: all
    healthcheck:
      test: ["CMD", "curl", "-fsS", "http://127.0.0.1:3000/health"]
      interval: 3s
      timeout: 5s
      retries: 30

volumes:
  postgres:
`},
		after(
			"deploy/compose.app.yml",
			"    APP_SMTP_PORT: \"1025\"\n",
			"    APP_GOTENBERG_URL: http://gotenberg:3000\n",
		),
		after(
			"deploy/compose.app.yml",
			"      mailpit: { condition: service_started }\n",
			"      gotenberg: { condition: service_healthy }\n",
		),
		{".env.example", "# Signs access tokens.", `# Prints PDFs: the Gotenberg in deploy/compose.yml. Empty to go without.
APP_GOTENBERG_URL=http://127.0.0.1:3040

# Signs access tokens.`},
		{
			"internal/README.md",
			"`mail`, `notify`, and `exports` |",
			"`mail`, `notify`, `pdf`, and `exports` |",
		},
	}
}
