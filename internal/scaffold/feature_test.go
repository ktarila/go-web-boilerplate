package scaffold

import (
	"errors"
	"fmt"
	"go/format"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

func fixture(t *testing.T, name string) Spec {
	t.Helper()
	f, err := os.Open("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	s, err := ReadSpec(f)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// notInUse renames a spec, as a project may have made the feature itself.
func notInUse(s Spec) Spec {
	s.Name, s.Singular = "sample_things", "sample_thing"
	return s
}

// spoiled is a spec with one change to it.
func spoiled(t *testing.T, name string, change func(*Spec)) error {
	t.Helper()
	s := fixture(t, name)
	change(&s)
	return s.Check()
}

func TestEveryAnswerIsNeeded(t *testing.T) {
	for want, change := range map[string]func(*Spec){
		"name: say":                 func(s *Spec) { s.Name = "" },
		"singular: say":             func(s *Spec) { s.Singular = "" },
		"title: say":                func(s *Spec) { s.Title = "" },
		"view: say":                 func(s *Spec) { s.View = "" },
		"create: say":               func(s *Spec) { s.Create = "" },
		"verb: say":                 func(s *Spec) { s.Verb = "" },
		"edit: say":                 func(s *Spec) { s.Edit = "" },
		"delete: say":               func(s *Spec) { s.Delete = "" },
		"notify: say":               func(s *Spec) { s.Notify = "" },
		"fields: add":               func(s *Spec) { s.Fields = nil },
		"fields.1.label (supplier)": func(s *Spec) { s.Fields[1].Label = "" },
		"fields.1.type (supplier)":  func(s *Spec) { s.Fields[1].Type = "" },
		"fields.1.required":         func(s *Spec) { s.Fields[1].Required = nil },
		"fields.1.max":              func(s *Spec) { s.Fields[1].Max = 0 },
		"fields.3.places":           func(s *Spec) { s.Fields[3].Places = 0 },
		"fields.3.least":            func(s *Spec) { s.Fields[3].Least = "" },
		"fields.5.most":             func(s *Spec) { s.Fields[5].Most = "" },
		"fields.10.choices":         func(s *Spec) { s.Fields[10].Choices = nil },
		"fields.12.accept":          func(s *Spec) { s.Fields[12].Accept = nil },
		"fields.12.most":            func(s *Spec) { s.Fields[12].Most = "" },
		"fields.12.megabytes":       func(s *Spec) { s.Fields[12].Megabytes = 0 },
	} {
		if err := spoiled(t, "products", change); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("no %q in: %v", want, err)
		}
	}
}

// photos is a field, made one for files.
func photos(f Field, accept, most string) Field {
	f.Type, f.Max, f.Accept, f.Most, f.Megabytes = Files, 0, []string{accept}, most, 5
	return f
}

func TestAnAnswerNoCodeIsWrittenForIsRefused(t *testing.T) {
	no := false
	for name, change := range map[string]func(*Spec){
		"a private list":           func(s *Spec) { s.View = "author" },
		"no such role":             func(s *Spec) { s.Create = "boss" },
		"adds but does not see":    func(s *Spec) { s.View, s.Create = "admin", "user" },
		"deletes but does not see": func(s *Spec) { s.View, s.Delete = "admin", "user" },
		"edits but does not see": func(s *Spec) {
			s.View, s.Edit = "admin", "author or user"
		},
		"adding called edit": func(s *Spec) { s.Verb = "edit" },
		"files of an unknown kind": func(s *Spec) {
			s.Fields[1] = photos(s.Fields[1], "films", "2")
		},
		"too many files": func(s *Spec) {
			s.Fields[1] = photos(s.Fields[1], "pictures", "21")
		},
		"files and a number in name": func(s *Spec) {
			s.Name, s.Fields[1] = "form2", photos(s.Fields[1], "PDFs", "2")
		},
		"a size for a text":          func(s *Spec) { s.Fields[1].Megabytes = 2 },
		"tells someone":              func(s *Spec) { s.Notify = "admin" },
		"a word of Go":               func(s *Spec) { s.Name = "types_type"; s.Verb = "func" },
		"a word of SQL":              func(s *Spec) { s.Name = "order" },
		"a component of the page":    func(s *Spec) { s.Singular = "button" },
		"one name for both":          func(s *Spec) { s.Singular = s.Name },
		"a path as a name":           func(s *Spec) { s.Name = "../notices" },
		"a quote in a label":         func(s *Spec) { s.Title = "It's" },
		"code in a label":            func(s *Spec) { s.Fields[1].Label = "{alert(1)}" },
		"a column every record has":  func(s *Spec) { s.Fields[1].Name = "created_at" },
		"two of one name":            func(s *Spec) { s.Fields[1].Name = "title" },
		"two of one label":           func(s *Spec) { s.Fields[1].Label = "title" },
		"a first field left out":     func(s *Spec) { s.Fields[0].Required = &no },
		"a first field that is long": func(s *Spec) { s.Fields[0].Type = LongText },
		"a limit for another type":   func(s *Spec) { s.Fields[1].Least = "1" },
		"a number Go reads as octal": func(s *Spec) {
			s.Fields[1].Type, s.Fields[1].Max = Whole, 0
			s.Fields[1].Least, s.Fields[1].Most = "010", "20"
		},
	} {
		if err := spoiled(t, "notices", change); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	for _, text := range []string{
		`{"update": "author"}`,
		`{"workflow": ["open", "closed"]}`,
		`{"colour": "red"}`,
		`not JSON`,
	} {
		if _, err := ReadSpec(strings.NewReader(text)); err == nil {
			t.Errorf("%s was accepted", text)
		}
	}
}

// typed is what a person types to give a spec's answers.
func typed(s Spec) []string {
	out := []string{s.Singular, s.Title}
	for _, f := range s.Fields {
		out = append(out, f.Name, f.Label, string(f.Type))
		if f.Type != YesNo {
			out = append(out, map[bool]string{true: "yes", false: "no"}[*f.Required])
		}
		switch f.Type {
		case Text, LongText:
			out = append(out, fmt.Sprint(f.Max))
		case Decimal:
			out = append(out, fmt.Sprint(f.Places), f.Least, f.Most)
		case Whole:
			out = append(out, f.Least, f.Most)
		case Files:
			out = append(out, strings.Join(f.Accept, ", "), f.Most, fmt.Sprint(f.Megabytes))
		case Chosen:
			var all []string
			for _, c := range f.Choices {
				all = append(all, c.Value+"="+c.Label)
			}
			out = append(out, strings.Join(all, ", "))
		}
	}
	return append(out, "", s.View, s.Create, s.Verb, s.Edit, s.Delete, s.Notify)
}

func guide(answers []string) Guide {
	return Guide{
		Out: io.Discard,
		Ask: func(string) (string, error) {
			if len(answers) == 0 {
				return "", errors.New("no answer was given")
			}
			next := answers[0]
			answers = answers[1:]
			return next, nil
		},
	}
}

func TestAskingGivesTheSameSpecAsAFile(t *testing.T) {
	for _, name := range []string{"notices", "products"} {
		want := fixture(t, name)
		got, err := guide(typed(want)).Spec(want.Name)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v\n%+v\n%+v", name, err, got, want)
		}
	}

	// A wrong answer is asked for again, and a missing one ends it.
	want := fixture(t, "notices")
	answers := typed(want)
	if _, err := guide(answers[:len(answers)-1]).Spec("notices"); err == nil {
		t.Error("the last question was not answered")
	}
	answers = slices.Insert(answers, len(answers)-2, "the boss")
	answers = slices.Insert(answers, 0, "Not A Name", "")
	if got, err := guide(answers).Spec("notices"); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\n%+v", err, got)
	}
}

func TestAChoiceCanBeTypedAsItsNumber(t *testing.T) {
	who := []string{nobody, author, "admin"}
	for typed, want := range map[string]string{
		"1":               nobody,
		"3":               "admin",
		"0":               "0",
		"4":               "4",
		"author or admin": "author or admin",
	} {
		if got := chosen(typed, who); got != want {
			t.Errorf("%q: %q, not %q", typed, got, want)
		}
	}
	yesOrNo := []string{"yes", "no"}
	for typed, want := range map[string]string{"y": "yes", "N": "no", "2": "no", "maybe": "maybe"} {
		if got := chosen(typed, yesOrNo); got != want {
			t.Errorf("%q: %q, not %q", typed, got, want)
		}
	}
}

// The questions suggest words for adding a record, which have to be allowed.
func TestTheSuggestedVerbsWillDo(t *testing.T) {
	for _, verb := range []string{"post", "add"} {
		if why := checkVerb(verb); why != "" {
			t.Errorf("%s: %s", verb, why)
		}
	}
}

// The lines that wire a feature in have to fit the project as it is now.
func TestAFeatureFitsTheProject(t *testing.T) {
	for _, name := range []string{"notices", "products"} {
		s, err := NewStage("../..")
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		spec := notInUse(fixture(t, name))
		if err := s.Free(spec); err != nil {
			t.Fatal(err)
		}
		f, err := s.feature(spec)
		if err != nil {
			t.Fatal(err)
		}
		f.Model = f.One
		if err := s.write(f); err != nil {
			t.Fatal(err)
		}
		all := changes(t, s)
		if len(all) < 14 {
			t.Errorf("only %d files: %v", len(all), all)
		}
		for _, c := range all {
			if strings.HasSuffix(c.Name, ".go") {
				if err := s.gofmt(c.Name); err != nil {
					t.Error(err)
				}
			}
		}
		if err := s.Free(spec); err == nil {
			t.Error("it could be written a second time")
		}
	}
}

func TestATakenNameIsRefused(t *testing.T) {
	s, err := NewStage("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for want, change := range map[string]func(*Spec){
		"internal/users is there already":      func(s *Spec) { s.Name = "users" },
		"the table audit_log is there already": func(s *Spec) { s.Name = "audit_log" },
		"operation called addUser": func(s *Spec) {
			s.Singular, s.Verb = "user", "add"
		},
		"a type called Job": func(s *Spec) { s.Singular = "job" },
		"a page at design":  func(s *Spec) { s.Name = "design" },
	} {
		spec := notInUse(fixture(t, "notices"))
		change(&spec)
		if err := s.Free(spec); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("no %q in: %v", want, err)
		}
	}
	if all := changes(t, s); len(all) != 0 {
		t.Errorf("looking changed %v", all)
	}
}

// Every rule that can be answered gives Go that parses, and a route that lets in
// those the voter may agree with, and nobody else.
func TestTheRouteAndTheVoterAgree(t *testing.T) {
	roles := []string{}
	for _, r := range domain.Roles {
		roles = append(roles, string(r))
	}
	deleters := append([]string{nobody, author}, roles...)
	for _, r := range roles {
		deleters = append(deleters, orAuthor+r)
	}
	n := 0
	for _, view := range append([]string{everyone}, roles...) {
		for _, create := range roles {
			for _, remove := range deleters {
				// Editing has the same answers, so each is tried there too, with another for deleting.
				spec := fixture(t, "products")
				spec.View, spec.Create, spec.Delete = view, create, remove
				spec.Edit = deleters[(n+1)%len(deleters)]
				if spec.Check() != nil {
					continue
				}
				n++
				f := feature{
					names:  newNames(spec),
					Spec:   spec,
					Module: "example.com/x",
					Model:  "ShopProduct",
				}
				for _, given := range spec.Fields {
					f.Fields = append(f.Fields, field{
						given,
						goName(given.Name),
						jsonName(given.Name),
					})
				}
				for name := range f.files() {
					var out strings.Builder
					if err := templates.ExecuteTemplate(&out, name+".tmpl", f); err != nil {
						t.Fatal(err)
					}
					if strings.HasSuffix(name, ".go") {
						if _, err := format.Source([]byte(out.String())); err != nil {
							t.Fatalf("%s, %s, %s: %s: %v", view, create, remove, name, err)
						}
					}
				}
				for _, who := range []rule{f.Edits(), f.Deletes()} {
					for _, r := range domain.Roles {
						voter := who.Author() && holds(r, create) || who.any(r)
						route := slices.ContainsFunc(roles, func(role string) bool {
							return slices.Contains(who.Access(), roleInGo(role)) && holds(r, role)
						})
						if voter != route {
							t.Errorf(
								"%q, added by the %s: for the %s the voter says %t and the route %t",
								who.who,
								create,
								r,
								voter,
								route,
							)
						}
					}
				}
			}
		}
	}
	if n < 20 {
		t.Errorf("only %d were tried", n)
	}
}

// The browser test of a role with no sample account signs in as the admin, who may
// delete what the role may not.
func TestTheAdminStandsInForARoleWithNoAccount(t *testing.T) {
	spec := fixture(t, "products") // only an admin deletes
	spec.View, spec.Create = everyone, "user"
	f := feature{names: newNames(spec), Spec: spec}
	if f.Creator() != "admin" || !f.Deletes().Sample() || f.Deletes().Creator() {
		t.Errorf(
			"without an account: %s, %t, %t",
			f.Creator(),
			f.Deletes().Sample(),
			f.Deletes().Creator(),
		)
	}
	f.People = []person{{Role: "user", HasSample: true}}
	if f.Creator() != "user" || f.Deletes().Sample() {
		t.Errorf("with one: %s, %t", f.Creator(), f.Deletes().Sample())
	}
}

// The generator that fails is sqlc, which here is a script that always does.
func TestAGeneratorThatFailsChangesNothing(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"go.mod",
		"api/openapi.json",
		"internal/app/app.go",
		"internal/cli/db_seed.go",
		"internal/store/models.go",
		"frontend/src/routes/index.tsx",
	} {
		text, err := os.ReadFile(filepath.Join("../..", name))
		if err != nil {
			t.Fatal(err)
		}
		write(t, root, name, string(text))
	}
	s, err := NewStage(root)
	if err != nil {
		t.Fatal(err)
	}
	spec := notInUse(fixture(t, "notices"))
	if err := s.Feature(t.Context(), spec); err == nil || !strings.Contains(err.Error(), "make") {
		t.Errorf("without the tools: %v", err)
	}
	s.Close()

	write(t, root, "frontend/node_modules/x", "x")
	write(t, root, "tools/bin/sqlc", "#!/bin/sh\necho no such table\nexit 1\n")
	if err := os.Chmod(filepath.Join(root, "tools/bin/sqlc"), 0o755); err != nil {
		t.Fatal(err)
	}
	before := tree(t, root)
	if s, err = NewStage(root); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Feature(t.Context(), spec); err == nil || !strings.Contains(err.Error(), "no such table") {
		t.Errorf("%v", err)
	}
	if !maps.Equal(before, tree(t, root)) {
		t.Error("the project was changed")
	}
}
