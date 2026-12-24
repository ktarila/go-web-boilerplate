package domain

import (
	"reflect"
	"testing"
	"time"
)

type things struct {
	Text   string     `query:"search"`
	Place  string     `query:"place" enum:"open,closed"`
	Mine   bool       `query:"mine" doc:"Only yours."`
	Active *bool      `query:"active"`
	From   *time.Time `query:"from"`
	To     *time.Time `query:"to,end"`
	Inside string     // not asked for by name
	Paging
}

func TestAListSaysWhatNarrowsItOnce(t *testing.T) {
	got := ReadFilters[things](Filters{
		"search": "ink",
		"place":  "open",
		"mine":   "true",
		"active": "false",
		"from":   "2026-01-31",
		"to":     "2026-01-31",
		"page":   "3",
		"size":   "50",
		"sort":   "-name",
		"Inside": "x",
		"other":  "y",
	})
	if got.Text != "ink" || got.Place != "open" || !got.Mine || got.Active == nil || *got.Active || got.Inside != "" {
		t.Errorf("read %+v", got)
	}
	if got.Paging != (Paging{Page: 3, Size: 50, Sort: "-name"}) {
		t.Errorf("paged %+v", got.Paging)
	}
	if got.From == nil || got.To == nil || got.To.Sub(*got.From) != 24*time.Hour {
		t.Errorf("one day is from %v to %v", got.From, got.To)
	}
	want := []Filter{
		{Name: "search", Type: "string"},
		{Name: "place", Type: "string", Enum: []string{"open", "closed"}},
		{Name: "mine", Type: "boolean", Doc: "Only yours."},
		{Name: "active", Type: "boolean"},
		{Name: "from", Type: "string"},
		{Name: "to", Type: "string"},
	}
	if fs := FiltersOf[things](); !reflect.DeepEqual(fs, want) {
		t.Errorf("described as %+v", fs)
	}
}

func TestWhatCannotBeReadNarrowsNothing(t *testing.T) {
	got := ReadFilters[things](Filters{
		"active": "perhaps",
		"from":   "yesterday",
		"page":   "two",
		"mine":   "yes",
	})
	if got != (things{}) {
		t.Errorf("read %+v", got)
	}
}
