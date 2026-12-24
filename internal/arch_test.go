package internal_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const module = "github.com/ktarila/go-web-boilerplate/"

// features may import only those to their left. Add a new one at the end.
var features = []string{"users", "tickets"}

// leaves are shared vocabulary: they import nothing of ours but each other.
var leaves = []string{"domain", "reqctx", "config"}

// violation says what is wrong with one package importing another, or "".
// Both are paths within the module, such as internal/tickets.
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

// The rules themselves, so that TestImports passing means something.
func TestImportRules(t *testing.T) {
	for _, c := range []struct {
		pkg, imports string
		allowed      bool
	}{
		{"internal/tickets", "internal/users", true},
		{"internal/users", "internal/tickets", false},
		{"internal/workflow", "internal/tickets", false},
		{"internal/domain", "internal/postgres", false},
		{"internal/domain", "db", false},
		{"internal/server/api", "internal/tickets", true},
		{"internal/server/api", "internal/store", false},
		{"internal/cli", "internal/store", false},
		{"internal/cli", "internal/server", true},
		{"internal/tickets", "internal/server/core", false},
		{"internal/tickets", "internal/store", true},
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
