package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

// The preset is a list of edits to files that go on changing. This says so when
// one no longer fits, or when the example is mentioned somewhere new.
func TestTheCMSPresetFits(t *testing.T) {
	s, err := scaffold.NewStage("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := withoutTickets(s); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(templateOnly[1:]...); err != nil {
		t.Fatal(err)
	}

	mayMention := []string{
		"docs/symfony-to-go.md", // it says that its examples are not in the project
		"internal/server/swagger/",
		// Generated again once the preset has been applied.
		"api/openapi.json",
		"frontend/src/api/schema.d.ts",
		"internal/store/models.go",
	}
	err = filepath.WalkDir(s.Dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		name, _ := filepath.Rel(s.Dir, path)
		for _, m := range mayMention {
			if strings.HasPrefix(name, m) {
				return nil
			}
		}
		text, err := os.ReadFile(path)
		for i, line := range strings.Split(string(text), "\n") {
			if strings.Contains(strings.ToLower(line), "ticket") {
				t.Errorf("%s:%d still mentions the example: %s", name, i+1, strings.TrimSpace(line))
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
