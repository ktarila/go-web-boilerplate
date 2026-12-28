package cli

import (
	"strings"
	"testing"
)

// Each stops before a copy of the project is made.
func TestAFeatureIsNotGuessedAt(t *testing.T) {
	const notices = "../scaffold/testdata/notices.json"
	for name, c := range map[string]struct {
		typed string
		args  []string
		want  string
	}{
		"no name": {"", nil, "give the feature's name, or a spec"},
		"both": {
			"",
			[]string{"notices", "--spec", notices},
			"give the feature's name, or a spec",
		},
		"no answers": {"", []string{"notices"}, "no answer was given"},
		"some answers": {
			"notice\nNotices\n",
			[]string{"notices", "--apply"},
			"no answer was given",
		},
		"no such file":  {"", []string{"--spec", "none.json"}, "none.json"},
		"not a feature": {"", []string{"--spec", "app.go"}, "not JSON"},
	} {
		code, out, errs := run(t, "dev", c.typed, append([]string{"feature:new"}, c.args...)...)
		if code != 1 || out != "" || !strings.Contains(errs, c.want) {
			t.Errorf("%s: exit %d, %q, %q", name, code, out, errs)
		}
	}
}
