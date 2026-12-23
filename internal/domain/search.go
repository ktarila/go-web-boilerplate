package domain

import (
	"strings"
	"time"
)

// Search is what every list is asked for: words to find, days to fall within,
// and which page. A list adds its own filters beside it.
type Search struct {
	Text string
	// From and To are days, 2006-01-02, both included. A blank end is open.
	From, To string
	Paging
}

// Choice is one option of a list.
type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Find is what a combo box asks: the choices holding the words typed, or the
// one already made (Picked), whose name it needs.
type Find struct {
	Search, Picked string
	Limit          int32
}

// Clean trims the words and drops a day that is not one.
func (s Search) Clean() Search {
	s.Text = strings.TrimSpace(s.Text)
	day := func(d string) string {
		if _, err := time.Parse(time.DateOnly, d); err != nil {
			return ""
		}
		return d
	}
	s.From, s.To = day(s.From), day(s.To)
	return s
}

// Matches says whether the words are in any of the fields, whatever the case.
func (s Search) Matches(fields ...string) bool {
	text := strings.ToLower(s.Text)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), text) {
			return true
		}
	}
	return false
}
