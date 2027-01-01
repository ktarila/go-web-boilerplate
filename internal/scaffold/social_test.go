package scaffold

import (
	"regexp"
	"strings"
	"testing"
)

// The API has one name for each type, whatever package it is in, and the social logins are added
// to projects with types of their own. So theirs say what they are for.
func TestTheTypesOfSocialLoginsClashWithNoOthers(t *testing.T) {
	text, err := templateFS.ReadFile("templates/social/internal/social/social.go.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	kinds := regexp.MustCompile(`(?ms)^type (\w+) struct \{(.*?)^\}`).
		FindAllStringSubmatch(string(text), -1)
	sent := 0
	for _, kind := range kinds {
		if !strings.Contains(kind[2], "`json:") {
			continue
		}
		sent++
		if !strings.HasPrefix(kind[1], "Social") {
			t.Errorf("%s needs a name that starts with Social", kind[1])
		}
	}
	if sent == 0 {
		t.Error("found no type that the API sends")
	}
}
