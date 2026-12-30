package scaffold

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Import is the answers an import is made from.
type Import struct {
	Feature string  `json:"feature"` // the feature it is part of: purchase_orders
	Fields  []Field `json:"fields"`  // a label is the heading in the file
}

func (m Import) spec() Spec { return Spec{Name: m.Feature, Fields: m.Fields, file: true} }

// Check reports every answer that is missing, or that no code is written for.
func (m Import) Check() error {
	var p problems
	if why := checkFeature(m.Feature); why != "" {
		p.add("feature: %s", why)
	}
	m.spec().checkFields(&p)
	return errors.Join(p...)
}

func checkFeature(name string) string {
	if !snake.MatchString(name) || len(name) > 40 {
		return "say which feature it is part of, as its folder in internal/ is called, such as users"
	}
	return ""
}

// ReadImport reads the answers from JSON, refusing what it does not know.
func ReadImport(r io.Reader) (Import, error) {
	text, err := io.ReadAll(r)
	if err != nil {
		return Import{}, err
	}
	var m Import
	strict := json.NewDecoder(bytes.NewReader(text))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&m); err != nil {
		return Import{}, fmt.Errorf("the spec cannot be used: %w", err)
	}
	return m, m.Check()
}

// Import asks for the fields of an import into a feature.
func (g Guide) Import(feature string) (Import, error) {
	s := Spec{Name: feature, file: true}
	if why := checkFeature(feature); why != "" {
		return Import{}, fmt.Errorf("feature: %s", why)
	}
	g.title("An import into " + feature)
	err := g.fields(&s)
	m := Import{Feature: s.Name, Fields: s.Fields}
	if err != nil {
		return m, err
	}
	return m, m.Check()
}

// importing is a feature that is there, and what its import is made of.
type importing struct {
	feature
	AppField string // its field in App
	Type     string // its module
	Receiver string // what its methods call the module
}

// Import writes an import into a feature in the copy: its files, and the line that adds
// its command. The code is compiled before it returns.
func (s *Stage) Import(ctx context.Context, m Import) error {
	if err := s.writeImport(m); err != nil {
		return err
	}
	if err := s.Format(ctx); err != nil {
		return err
	}
	s.step("Compiling")
	pkg := newNames(m.spec()).Package
	return s.run(ctx, ".", "go", "vet", "./internal/"+pkg, "./internal/cli")
}

func (s *Stage) writeImport(m Import) error {
	if err := m.Check(); err != nil {
		return err
	}
	f, err := s.importing(m)
	if err != nil {
		return err
	}
	if err := s.render(f, map[string]string{
		"import.go":      "internal/" + f.Package + "/import.go",
		"import_test.go": "internal/" + f.Package + "/import_test.go",
		"import_cmd.go":  "internal/cli/import_" + f.Package + ".go",
	}); err != nil {
		return err
	}
	mark := "// make import adds a command above this line."
	return s.Edit(Edit{
		File: "internal/cli/app.go",
		Old:  mark,
		New:  "import" + f.Plural + "Cmd(a),\n" + mark,
	})
}

// importing finds the feature: its module is a field of App.
func (s *Stage) importing(m Import) (importing, error) {
	f := importing{feature: feature{names: newNames(m.spec()), Spec: m.spec()}, Receiver: "m"}
	f.addFields(m.Fields)
	var err error
	if f.Module, err = s.module(); err != nil {
		return f, err
	}
	app, err := s.Read("internal/app/app.go")
	if err != nil {
		return f, err
	}
	there := regexp.MustCompile(`(?m)^\t(\w+)\s+\*` + f.Package + `\.(\w+)$`)
	found := there.FindStringSubmatch(app)
	if found == nil {
		return f, fmt.Errorf(
			"there is no feature called %s in internal/app/app.go. Write it first, with make feature NAME=%s",
			m.Feature,
			m.Feature,
		)
	}
	f.AppField, f.Type = found[1], found[2]

	files, err := filepath.Glob(filepath.Join(s.Dir, "internal", f.Package, "*.go"))
	if err != nil {
		return f, err
	}
	method := regexp.MustCompile(`(?m)^func \((\w+) \*` + f.Type + `\) (\w+)`)
	for _, file := range files {
		text, err := s.Read("internal/" + f.Package + "/" + filepath.Base(file))
		if err != nil {
			return f, err
		}
		for _, found := range method.FindAllStringSubmatch(text, -1) {
			f.Receiver = found[1]
			if found[2] == "Import" {
				return f, fmt.Errorf(
					"%s has an Import already, in %s",
					m.Feature,
					filepath.Base(file),
				)
			}
		}
	}
	return f, nil
}

// HasRules reports whether a row can fail its checks by being empty.
func (f feature) HasRules() bool {
	return len(f.Required()) > 0 || f.Has(string(YesNo))
}

// Checked are the fields that need validate: all but a yes or no.
func (f feature) Checked() []field {
	return slices.DeleteFunc(slices.Clone(f.Fields), func(x field) bool { return x.Type == YesNo })
}

// CellRules are Rules for a cell, whose choices are written where they are used.
func (x field) CellRules() string {
	return strings.Replace(x.Rules(), x.Go+"Choices...", x.ChoicesInGo(), 1)
}
