package scaffold

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// goName is a name as sqlc writes it in Go: due_on is DueOn, and id is ID.
func goName(snake string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(snake, "_") {
		if part == "id" {
			out.WriteString("ID")
		} else if part != "" {
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return out.String()
}

// jsonName is a name as the API writes it: dueOn.
func jsonName(snake string) string {
	first, rest, _ := strings.Cut(snake, "_")
	return first + strings.ReplaceAll(goName(rest), "ID", "Id")
}

// columnsOfAll are what every record has, and what every list is asked with.
var columnsOfAll = []string{
	"id", "author", "author_id", "author_name", "created_at", "updated_at", "can", "total",
	"page", "size", "sort", "search", "text", "limit", "offset", "lim", "off", "paging",
}

// typesInUse are what every module's package calls its own things, and what
// every page imports.
var typesInUse = []string{
	"Search", "Tables", "New", "Edit", "Delete", "Vote", "FileLinks", "FilesField", "Pencil",
	"Uploaded", "Form",
	"Action", "Button", "Can", "Column", "Detail", "Dialog", "DialogButtons", "ListCard", "Loaded",
	"NotAllowed", "PageHeader", "Plus", "Schema", "SearchField", "SelectField", "Table", "When",
}

// usedInGo are names the generated files need for something else.
var usedInGo = []string{
	"context", "errors", "http", "strings", "testing", "time", "decimal", "slices", "slog", "sync",
	"actor", "main", "internal", "test", "tests", "vendor", "testdata", "options",
}

// sqlWords are the words Postgres keeps for itself.
var sqlWords = set(`all analyse analyze and any array as asc asymmetric authorization binary both case cast
	check collate collation column concurrently constraint create cross current_catalog current_date
	current_role current_schema current_time current_timestamp current_user default deferrable desc
	distinct do else end except false fetch for foreign freeze from full grant group having ilike in
	initially inner intersect into is isnull join lateral leading left like limit localtime
	localtimestamp natural not notnull null offset on only or order outer overlaps placing primary
	references returning right select session_user similar some symmetric system_user table tablesample
	then to trailing true union unique user using variadic verbose when where window with
	between bigint bit boolean char character coalesce dec decimal exists extract float greatest
	grouping inout int integer interval least national nchar none normalize nullif numeric out overlay
	position precision real row setof smallint substring time timestamp treat trim values varchar`)

func set(words string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(words) {
		out[w] = true
	}
	return out
}

// taken says why a word cannot name a package, a table or a method; "" if it can.
func taken(name string) string {
	pkg := strings.ReplaceAll(name, "_", "")
	switch {
	case token.IsKeyword(pkg), types.Universe.Lookup(pkg) != nil, slices.Contains(usedInGo, pkg):
		return "that word already means something in Go; choose another"
	case sqlWords[name]:
		return "that word is SQL's own; choose another"
	}
	return ""
}

// Free reports everything of the project's that a feature of this name would
// run into. Nothing that is there already is ever replaced.
func (s *Stage) Free(spec Spec) error {
	n := newNames(spec)
	var p problems
	for _, path := range []string{
		"internal/" + n.Package,
		"internal/server/api/" + n.Package + ".go",
		"internal/server/" + n.Package + "_test.go",
		"db/queries/" + n.Table + ".sql",
		"frontend/src/features/" + n.Path,
		"frontend/e2e/" + n.Path + ".spec.ts",
	} {
		if s.Has(path) {
			p.add("%s is there already", path)
		}
	}

	migrations, err := filepath.Glob(filepath.Join(s.Dir, "db/migrations/*.sql"))
	if err != nil {
		return err
	}
	table := regexp.MustCompile(
		`(?i)CREATE\s+(TABLE|VIEW)\s+(IF\s+NOT\s+EXISTS\s+)?` + n.Table + `\b`,
	)
	for _, path := range migrations {
		name := filepath.Base(path)
		if strings.HasSuffix(name, "_"+n.Table+".sql") {
			p.add("there is a migration called %s already", name)
		}
		text, err := s.Read("db/migrations/" + name)
		if err != nil {
			return err
		}
		if table.MatchString(text) {
			p.add("the table %s is there already, from %s", n.Table, name)
		}
	}

	if err := s.freeInAPI(n, spec, &p); err != nil {
		return err
	}
	app, err := s.Read("internal/app/app.go")
	if err != nil {
		return err
	}
	if regexp.MustCompile(`(?m)^\t` + n.Plural + `\s`).MatchString(app) {
		p.add("App has a field called %s already, in internal/app/app.go", n.Plural)
	}
	routes, err := s.Read("frontend/src/routes/index.tsx")
	if err != nil {
		return err
	}
	if strings.Contains(routes, "path: '"+n.Path+"'") {
		p.add("there is a page at %s already, in frontend/src/routes/index.tsx", n.Path)
	}
	return errors.Join(p...)
}

func (s *Stage) freeInAPI(n names, spec Spec, p *problems) error {
	text, err := s.Read("api/openapi.json")
	if err != nil {
		return err
	}
	var api struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal([]byte(text), &api); err != nil {
		return fmt.Errorf("api/openapi.json: %w", err)
	}
	ours := []string{n.ListOp, n.CreateOp, n.EditOp, n.DeleteOp, n.FileOp}
	for _, f := range spec.Fields {
		if f.Type == Files {
			ours = append(ours, "upload"+n.One+goName(f.Name))
		}
	}
	for path, methods := range api.Paths {
		if path == "/api/v1/"+n.Path || strings.HasPrefix(path, "/api/v1/"+n.Path+"/") {
			p.add("the API has %s already", path)
		}
		for _, op := range methods {
			if slices.Contains(ours, op.OperationID) {
				p.add("the API has an operation called %s already", op.OperationID)
			}
		}
	}
	for _, name := range []string{
		n.One,
		"New" + n.One,
		"Edit" + n.One,
		n.One + "Page",
		n.One + "Can",
	} {
		if _, there := api.Components.Schemas[name]; there {
			p.add("the API has a type called %s already", name)
		}
	}
	return nil
}
