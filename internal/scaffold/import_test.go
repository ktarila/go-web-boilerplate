package scaffold

import (
	"go/format"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func staff(t *testing.T) Import {
	t.Helper()
	f, err := os.Open("testdata/import.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	m, err := ReadImport(f)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAskingGivesTheSameImportAsAFile(t *testing.T) {
	want := staff(t)
	// The answers of a feature, without its names and without who may do what.
	all := typed(want.spec())
	got, err := guide(all[2 : len(all)-5]).Import(want.Feature)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\n%+v\n%+v", err, got, want)
	}
}

func TestAnImportThatCannotBeWrittenIsRefused(t *testing.T) {
	for want, change := range map[string]func(*Import){
		"feature: say":    func(m *Import) { m.Feature = "" },
		"fields: add":     func(m *Import) { m.Fields = nil },
		"two with that n": func(m *Import) { m.Fields[1].Name = "id" },
		"two with that l": func(m *Import) { m.Fields[1].Label = "Notes" },
		"fields.1.max":    func(m *Import) { m.Fields[1].Max = 0 },
	} {
		m := staff(t)
		change(&m)
		if err := m.Check(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("no %q in: %v", want, err)
		}
	}
	if _, err := ReadImport(strings.NewReader(`{"view": "everyone"}`)); err == nil {
		t.Error("an answer it does not know was accepted")
	}
}

func TestAnImportFitsTheProject(t *testing.T) {
	s, err := NewStage("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	m := staff(t)
	if s.Has("internal/users/import.go") {
		t.Skip("users has an import")
	}
	if err := s.writeImport(m); err != nil {
		t.Fatal(err)
	}
	if all := changes(t, s); len(all) != 4 {
		t.Errorf("%v", all)
	}
	for _, c := range changes(t, s) {
		if err := s.gofmt(c.Name); err != nil {
			t.Error(err)
		}
	}
	text, err := s.Read("internal/users/import.go")
	if err != nil || !strings.Contains(text, "func (s *Users) Import(") {
		t.Errorf("%v\n%s", err, text)
	}
	if err := s.writeImport(m); err == nil || !strings.Contains(err.Error(), "Import already") {
		t.Errorf("a second time: %v", err)
	}
	m.Feature = "no_such_things"
	if err := s.writeImport(m); err == nil || !strings.Contains(err.Error(), "make feature") {
		t.Errorf("no such feature: %v", err)
	}
}

// Each kind of field alone, as what is imported depends on them.
func TestAnImportOfAnyOneFieldIsGo(t *testing.T) {
	for _, given := range staff(t).Fields {
		m := Import{Feature: "things", Fields: []Field{given}}
		if err := m.Check(); err != nil {
			t.Fatal(err)
		}
		f := importing{
			feature:  feature{names: newNames(m.spec()), Spec: m.spec(), Module: "example.com/x"},
			AppField: "Things",
			Type:     "Things",
			Receiver: "m",
		}
		f.addFields(m.Fields)
		for _, name := range []string{"import.go", "import_test.go", "import_cmd.go"} {
			var out strings.Builder
			if err := templates.ExecuteTemplate(&out, name+".tmpl", f); err != nil {
				t.Fatal(err)
			}
			if _, err := format.Source([]byte(out.String())); err != nil {
				t.Errorf("%s of %s: %v", name, given.Name, err)
			}
			if name == "import.go" && strings.Contains(out.String(), "/validate\"") != (given.Type != YesNo) {
				t.Errorf("%s: the import of validate is wrong", given.Name)
			}
		}
	}
}

func TestSocialLoginsFitTheProject(t *testing.T) {
	s, err := NewStage("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Has("internal/social") {
		t.Skip("they have been added")
	}
	if err := s.writeSocialLogins(); err != nil {
		t.Fatal(err)
	}
	for _, c := range changes(t, s) {
		text, err := s.Read(c.Name)
		if err != nil || strings.Contains(text, "[[.Module]]") {
			t.Errorf("%s: %v, or the module's name is missing", c.Name, err)
		}
		if strings.HasSuffix(c.Name, ".go") {
			if err := s.gofmt(c.Name); err != nil {
				t.Error(err)
			}
		}
	}
	if err := s.writeSocialLogins(); err == nil {
		t.Error("they could be added a second time")
	}
}

// The colours and corners in theme.css are there to be changed.
func TestSocialLoginsFitARebrandedProject(t *testing.T) {
	s, err := NewStage("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Has("internal/social") {
		t.Skip("they have been added")
	}
	const theme = "frontend/src/styles/theme.css"
	text, err := s.Read(theme)
	if err != nil {
		t.Fatal(err)
	}
	text = regexp.MustCompile(`#[0-9a-f]{6}`).ReplaceAllString(text, "#123456")
	text = regexp.MustCompile(`\b\dpx;`).ReplaceAllString(text, "9px;")
	if err := os.WriteFile(filepath.Join(s.Dir, theme), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.writeSocialLogins(); err != nil {
		t.Fatal(err)
	}
}

func TestGotenbergFitsTheProject(t *testing.T) {
	s, err := NewStage("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Has("internal/pdf") {
		t.Skip("it has been added")
	}
	if err := s.writeGotenberg(); err != nil {
		t.Fatal(err)
	}
	for _, c := range changes(t, s) {
		if strings.HasSuffix(c.Name, ".go") {
			if err := s.gofmt(c.Name); err != nil {
				t.Error(err)
			}
		}
	}
	if err := s.writeGotenberg(); err == nil {
		t.Error("it could be added a second time")
	}
}

// Each adds lines beside the other's, which gofmt then lines up.
func TestGotenbergAndSocialLoginsFitInEitherOrder(t *testing.T) {
	for _, names := range [][]string{{"pdf", "social"}, {"social", "pdf"}} {
		s, err := NewStage("../..")
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		if s.Has("internal/pdf") || s.Has("internal/social") {
			t.Skip("one has been added")
		}
		for _, name := range names {
			write := s.writeGotenberg
			if name == "social" {
				write = s.writeSocialLogins
			}
			if err := write(); err != nil {
				t.Fatalf("%v: %v", names, err)
			}
			for _, c := range changes(t, s) {
				if strings.HasSuffix(c.Name, ".go") {
					if err := s.gofmt(c.Name); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
