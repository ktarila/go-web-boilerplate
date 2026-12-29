package filereader

import (
	"errors"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

type person struct {
	Name string `head:"Name"`
	Age  *int64 `head:"Age"`
}

func (p *person) check() error {
	v := validate.New()
	v.Text("Name", &p.Name, validate.Required)
	v.Given("Age", p.Age != nil)
	return v.Err()
}

func TestOneWrongRowRefusesTheFile(t *testing.T) {
	rows, err := Checked(strings.NewReader("Name,Age\nAda,36\n,40\nMusa,old\n"), (*person).check)
	var problems Problems
	if len(rows) != 0 || !errors.As(err, &problems) || len(problems) != 2 {
		t.Fatalf("%v, %v", rows, err)
	}
	want := "Row 3, Name: This cannot be empty.\nRow 4, Age: Enter a whole number."
	var rule *domain.RuleError
	if !errors.As(err, &rule) || rule.Message != want {
		t.Errorf("%v", err)
	}

	rows, err = Checked(strings.NewReader("Name,Age\nAda,36\n"), (*person).check)
	if err != nil || len(rows) != 1 || rows[0].Value.Name != "Ada" || Shown(rows[0].Value.Age) != int64(36) {
		t.Errorf("%+v, %v", rows, err)
	}
	if _, err := Checked(strings.NewReader("Name,Age\n"), (*person).check); !errors.As(err, &rule) {
		t.Errorf("no rows: %v", err)
	}
}

func TestManyProblemsAreCutShort(t *testing.T) {
	_, err := Checked(strings.NewReader("Name,Age\n"+strings.Repeat(",1\n", 25)), (*person).check)
	if err == nil || strings.Count(err.Error(), "\n") != 20 || !strings.HasSuffix(err.Error(), "And 5 more.") {
		t.Errorf("%v", err)
	}
}

func TestAChoiceIsReadAsPeopleTypeIt(t *testing.T) {
	for typed, want := range map[string]string{
		"Extra large": "extra_large",
		"small":       "small",
		"huge":        "huge",
		"":            "",
	} {
		if got := Choice(typed, "small", "extra_large"); got != want {
			t.Errorf("%q is %q", typed, got)
		}
	}
}
