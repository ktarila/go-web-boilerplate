package internal_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const module = "github.com/ktarila/go-web-boilerplate/"

// features may import only those to their left. Add a new one at the end.
var features = []string{
	"users",
	"tickets",
	// make feature adds a name above this line.
}

// leaves are shared vocabulary: they import nothing of ours but each other.
var leaves = []string{"domain", "reqctx", "config"}

// violation says what is wrong with one package importing another, or "".
// Both are paths within the module, such as internal/users.
func violation(pkg, imports string) string {
	from, fromInternal := strings.CutPrefix(pkg, "internal/")
	to, toInternal := strings.CutPrefix(imports, "internal/")
	if !fromInternal {
		return ""
	}
	from, rest, _ := strings.Cut(from, "/")
	to, _, _ = strings.Cut(to, "/")

	if slices.Contains(leaves, from) && !(toInternal && slices.Contains(leaves, to)) {
		return "shared vocabulary imports nothing else of ours"
	}
	if !toInternal {
		return ""
	}
	top := from == "server" || from == "cli" || from == "doctor"
	if to == "store" && top && rest != "store" {
		return "the web server and commands go through a module, never straight to SQL"
	}
	if to == "cli" || (to == "server" && from != "server" && from != "cli") {
		return "nothing below imports the web server or the command line"
	}
	j := slices.Index(features, to)
	if j < 0 || from == to || top || from == "app" || from == "apptest" {
		return ""
	}
	i := slices.Index(features, from)
	if i < 0 {
		return "general-purpose packages do not know about features"
	}
	if j > i {
		return "a feature imports only those before it: " + strings.Join(features, ", ")
	}
	return ""
}

func TestImports(t *testing.T) {
	out, err := exec.Command(
		"go",
		"list",
		"-f",
		`{{.ImportPath}}{{range .Imports}} {{.}}{{end}}`,
		module+"...",
	).Output()
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(out)) {
		words := strings.Fields(line)
		pkg := strings.TrimPrefix(words[0], module)
		for _, w := range words[1:] {
			if imports, ours := strings.CutPrefix(w, module); ours {
				if why := violation(pkg, imports); why != "" {
					t.Errorf("%s imports %s: %s", pkg, imports, why)
				}
			}
		}
	}
}

// tracers are the shared modules that record the steps, each in one place for everybody.
var tracers = []string{
	"authz",    // voters
	"cli",      // commands
	"jobs",     // jobs
	"mail",     // emails, which do not go over HTTP
	"notify",   // who was told
	"postgres", // actions and queries
	"server",   // requests and handlers
	"storage",  // files, as its library sends requests its own way
}

var (
	withoutContext = regexp.MustCompile(`(?i)\b(?:logger|slog)\.(?:Debug|Info|Warn|Error)\(`)
	byHand         = regexp.MustCompile(
		`[=!]= (?:actor|a)\.ImpersonatorID|\b(?:actor|a)\.ImpersonatorID [=!]= [^"]`,
	)
)

// What a feature would have to remember at each place, and has a shorter way that cannot be
// got wrong.
func TestTheShortWayIsUsed(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") ||
			strings.HasSuffix(path, "_test.go") {
			return err
		}
		from, _, _ := strings.Cut(filepath.ToSlash(path), "/")
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		// Commands, and what starts and measures the server, belong to no request.
		outside := from == "cli" || from == "metrics" || path == filepath.Join("app", "metrics.go")
		for i, line := range strings.Split(string(text), "\n") {
			if !outside && withoutContext.MatchString(line) &&
				!strings.Contains(line, "// Without the context:") {
				t.Errorf(
					"%s:%d: logger.WarnContext(ctx, …) ties the line to its request",
					path,
					i+1,
				)
			}
			if from != "domain" && byHand.MatchString(line) {
				t.Errorf("%s:%d: actor.IsSelf(id) also counts the admin behind a user", path, i+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Tracing is automatic. A feature that had to ask for it could forget to, so none may: if a
// kind of step is missing, record it once in the module that all of them go through.
func TestFeaturesDoNotTrace(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.TrimSuffix(path, ".tmpl"), ".go") ||
			strings.HasSuffix(strings.TrimSuffix(path, ".tmpl"), "_test.go") {
			return err
		}
		from, _, _ := strings.Cut(filepath.ToSlash(path), "/")
		if from == "tracing" || slices.Contains(tracers, from) {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(text), `/internal/tracing"`) {
			t.Errorf("%s traces by hand: see internal/tracing/README.md", path)
		}
		if strings.Contains(string(text), "http.Transport{") {
			t.Errorf(
				"%s sends requests its own way, so they would be no steps: wrap it in tracing.Outgoing, in one of %v",
				path,
				tracers,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The rules themselves, so that TestImports passing means something.
func TestImportRules(t *testing.T) {
	for _, c := range []struct {
		pkg, imports string
		allowed      bool
	}{
		{"internal/tickets", "internal/users", true},
		{"internal/users", "internal/tickets", false},
		{"internal/workflow", "internal/users", false},
		{"internal/domain", "internal/postgres", false},
		{"internal/domain", "db", false},
		{"internal/server/api", "internal/users", true},
		{"internal/server/api", "internal/store", false},
		{"internal/cli", "internal/store", false},
		{"internal/cli", "internal/server", true},
		{"internal/users", "internal/server/core", false},
		{"internal/users", "internal/store", true},
		{"cmd/app", "internal/cli", true},
	} {
		if got := violation(c.pkg, c.imports) == ""; got != c.allowed {
			t.Errorf("%s importing %s: allowed = %v", c.pkg, c.imports, got)
		}
	}
}

// Every folder here says what it is for, in a README of its own.
func TestEveryFolderHasAReadme(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(e.Name(), "README.md")); err != nil {
			t.Errorf("internal/%s has no README.md", e.Name())
		}
	}
}

var (
	fenced = regexp.MustCompile("(?s)```.*?```")
	linked = regexp.MustCompile(`\]\(([^)\s]+)\)`)
)

// A guide that points at a file still points at one after the file moves.
func TestTheGuidesLeadSomewhere(t *testing.T) {
	out, err := exec.Command(
		"git",
		"-C",
		"..",
		"ls-files",
		"-co",
		"--exclude-standard",
		"*.md",
	).Output()
	if err != nil {
		t.Skip("needs git")
	}
	for name := range strings.Lines(string(out)) {
		guide := filepath.Join("..", strings.TrimSpace(name))
		text, err := os.ReadFile(guide)
		if err != nil {
			continue // deleted, and git has not been told yet
		}
		for _, link := range linked.FindAllStringSubmatch(
			fenced.ReplaceAllString(string(text), ""),
			-1,
		) {
			to, _, _ := strings.Cut(link[1], "#")
			if to == "" || strings.Contains(to, "://") || strings.HasPrefix(to, "mailto:") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(guide), to)); err != nil {
				t.Errorf("%s links to %s, which is not there", guide, link[1])
			}
		}
	}
}
