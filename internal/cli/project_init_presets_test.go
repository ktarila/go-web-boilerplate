package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

// A preset is a list of edits to files that go on changing. This says so when
// one no longer fits, or when what it leaves out is mentioned somewhere new.
func TestThePresetsFit(t *testing.T) {
	leftOut := map[string]*regexp.Regexp{
		"cms":      regexp.MustCompile(`(?i)ticket`),
		"standard": regexp.MustCompile(`(?i)ticket|\bcms|website|public (page|site)`),
	}
	for name, change := range presets {
		if change == nil {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if leftOut[name] == nil {
				t.Fatal("say in leftOut what this preset must not mention")
			}
			s, err := scaffold.NewStage("../..")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := change(s); err != nil {
				t.Fatal(err)
			}
			for _, file := range templateOnly {
				if s.Has(file) {
					if err := s.Remove(file); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := projectInit(s.Dir, "example.com/acme/shop", "Acme Shop"); err != nil {
				t.Fatal(err)
			}
			mentions(t, s.Dir, leftOut[name])
		})
	}
}

// mentions fails the test for each line of the project that has the words.
func mentions(t *testing.T, dir string, words *regexp.Regexp) {
	t.Helper()
	mayMention := []string{
		"docs/symfony-to-go.md", // it says that its examples are not in the project
		"internal/server/swagger/",
		// The command that offers the presets, which stays to refuse a second run.
		"Makefile",
		"internal/cli/project_init.go",
		// Generated again once the preset has been applied.
		"api/openapi.json",
		"frontend/src/api/schema.d.ts",
		"frontend/src/api/limits.ts",
		"internal/store/models.go",
	}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		name, _ := filepath.Rel(dir, path)
		for _, m := range mayMention {
			if strings.HasPrefix(name, m) {
				return nil
			}
		}
		text, err := os.ReadFile(path)
		for i, line := range strings.Split(string(text), "\n") {
			if words.MatchString(line) {
				t.Errorf("%s:%d still says %q", name, i+1, strings.TrimSpace(line))
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
