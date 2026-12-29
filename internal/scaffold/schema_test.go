package scaffold

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// schema is what these tests read of a JSON Schema.
type schema struct {
	Properties map[string]schemaOrFalse
	Required   []string
	Enum       []any
	Pattern    string
	Maximum    int
	Items      json.RawMessage
	AllOf      []schemaOrFalse
	If, Then   *schema
	// Definitions are the parts that others refer to.
	Definitions map[string]schema
}

// schemaOrFalse is a schema, or false for a property that may not be there.
type schemaOrFalse struct {
	schema
	Refused bool
}

func (s *schemaOrFalse) UnmarshalJSON(text []byte) error {
	if string(text) == "false" {
		s.Refused = true
		return nil
	}
	return json.Unmarshal(text, &s.schema)
}

func theSchema(t *testing.T) schema {
	t.Helper()
	text, err := os.ReadFile("../../docs/feature.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var s schema
	if err := json.Unmarshal(text, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// inJSON are the names a struct has in JSON.
func inJSON(of any) []string {
	var out []string
	for _, f := range reflect.VisibleFields(reflect.TypeOf(of)) {
		if f.IsExported() {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			out = append(out, name)
		}
	}
	return out
}

// same fails the test unless docs/feature.schema.json lists what the code does.
func same[G, W any](t *testing.T, what string, got []G, want []W) {
	t.Helper()
	var g, w []string
	for _, v := range got {
		g = append(g, fmt.Sprint(v))
	}
	for _, v := range want {
		w = append(w, fmt.Sprint(v))
	}
	slices.Sort(g)
	slices.Sort(w)
	if !slices.Equal(g, w) {
		t.Errorf("docs/feature.schema.json, %s: it has %q, and the code has %q", what, g, w)
	}
}

func TestTheSchemaSaysWhatTheCodeDoes(t *testing.T) {
	s := theSchema(t)
	field := s.Definitions["field"]

	answers := inJSON(Spec{})
	same(t, "required", s.Required, answers)
	delete(s.Properties, "$schema")
	same(t, "properties", slices.Collect(maps.Keys(s.Properties)), answers)
	same(t, "properties of a field", slices.Collect(maps.Keys(field.Properties)), inJSON(Field{}))

	who := []string{nobody, author}
	for _, r := range domain.Roles {
		who = append(who, string(r), orAuthor+string(r))
	}
	same(t, "role", s.Definitions["role"].Enum, domain.Roles)
	same(t, "who", s.Definitions["who"].Enum, who)
	same(t, "type", field.Properties["type"].Enum, Types)

	var kinds []string
	for _, a := range accepts {
		kinds = append(kinds, a.name)
	}
	var kind schema
	if err := json.Unmarshal(field.Properties["accept"].Items, &kind); err != nil {
		t.Fatal(err)
	}
	same(t, "accept", kind.Enum, kinds)

	if got := s.Definitions["name"].Pattern; got != snake.String() {
		t.Errorf("a name is %s in the schema, and %s in the code", got, snake)
	}
	if got := s.Properties["verb"].Pattern; got != word.String() {
		t.Errorf("a verb is %s in the schema, and %s in the code", got, word)
	}
}

// Each type of field needs the limits the schema says it does, and has no others.
func TestTheSchemaHasTheLimitsOfEachType(t *testing.T) {
	yes := true
	rules := map[Type]schema{}
	for _, rule := range theSchema(t).Definitions["field"].AllOf {
		rules[Type(rule.If.Properties["type"].Enum[0].(string))] = *rule.Then
	}
	for _, kind := range Types {
		rule, ok := rules[kind]
		if !ok {
			t.Errorf("docs/feature.schema.json has no limits for %s", kind)
			continue
		}
		needed := []string{}
		for _, l := range (Field{Type: kind, Required: &yes}).limits() {
			if l.why != "" {
				needed = append(needed, l.name)
			}
		}
		given := slices.DeleteFunc(slices.Clone(rule.Required), func(name string) bool {
			return name == "required"
		})
		same(t, "the limits of "+string(kind), given, needed)

		for name, p := range rule.Properties {
			if !p.Refused && p.Maximum > 0 {
				for over, refused := range []bool{false, true} {
					if got := refuses(kind, name, p.Maximum+over); got != refused {
						t.Errorf(
							"%s of %s: the schema allows %d at most, and the code does not agree",
							name,
							kind,
							p.Maximum,
						)
					}
				}
			}
		}
	}
}

// refuses reports whether the code refuses a limit of a field.
func refuses(kind Type, name string, n int) bool {
	f := Field{Type: kind}
	switch name {
	case "max":
		f.Max = n
	case "places":
		f.Places = n
	case "megabytes":
		f.Megabytes = n
	}
	return slices.ContainsFunc(f.limits(), func(l limit) bool {
		return l.name == name && l.why != ""
	})
}

func TestASpecMayNameItsSchema(t *testing.T) {
	text, err := os.ReadFile("testdata/notices.json")
	if err != nil {
		t.Fatal(err)
	}
	with := strings.Replace(string(text), "{", `{"$schema": "./docs/feature.schema.json",`, 1)
	s, err := ReadSpec(strings.NewReader(with))
	if err != nil || s.Name != "notices" {
		t.Errorf("%v, %q", err, s.Name)
	}
}
