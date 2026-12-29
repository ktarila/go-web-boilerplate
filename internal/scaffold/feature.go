package scaffold

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// The templates are the code as it will be read, with the answers in [[ ]].
// They follow docs/new-feature.md: change both together.
//
//go:embed templates
var templateFS embed.FS

var templates = template.Must(
	template.New("").Delims("[[", "]]").ParseFS(templateFS, "templates/*.tmpl"),
)

// names is what a feature is called in each place it is mentioned.
type names struct {
	Table, Package, Path string // purchase_orders, purchaseorders, purchase-orders
	Plural, One          string // PurchaseOrders, PurchaseOrder
	Words, OneWords      string // purchase orders, purchase order

	ListOp, CreateOp, EditOp, DeleteOp, FileOp string // the API's operations
	CreateMethod                               string // Post
	Routes                                     string // purchaseOrderRoutes
}

func newNames(s Spec) names {
	many, one := goName(s.Name), goName(s.Singular)
	return names{
		Table:        s.Name,
		Package:      strings.ReplaceAll(s.Name, "_", ""),
		Path:         strings.ReplaceAll(s.Name, "_", "-"),
		Plural:       many,
		One:          one,
		Words:        strings.ReplaceAll(s.Name, "_", " "),
		OneWords:     strings.ReplaceAll(s.Singular, "_", " "),
		ListOp:       "list" + many,
		CreateOp:     s.Verb + one,
		EditOp:       "edit" + one,
		DeleteOp:     "delete" + one,
		FileOp:       "get" + one + "File",
		CreateMethod: goName(s.Verb),
		Routes:       jsonName(s.Singular) + "Routes",
	}
}

// feature is what the templates are given.
type feature struct {
	names
	Spec   Spec
	Module string // from go.mod
	Model  string // sqlc's name for a row, which is its own idea of the singular
	Title  string
	Fields []field
	People []person
}

// person is one role, or none, and what it may do.
type person struct {
	Role        string // "" for an account with no roles
	Sees        bool
	Adds        bool
	Edits       bool // another's
	Deletes     bool // another's
	HasSample   bool // db:seed makes an account with this role
	Description string
}

// Feature writes a whole feature into the copy: its files, and the lines that
// wire it in. The code is generated and compiled before it returns.
func (s *Stage) Feature(ctx context.Context, spec Spec) error {
	if err := spec.Check(); err != nil {
		return err
	}
	if err := s.Ready(); err != nil {
		return err
	}
	if err := s.Free(spec); err != nil {
		return err
	}
	f, err := s.feature(spec)
	if err != nil {
		return err
	}

	// The table and its queries first: sqlc decides what a row is called.
	before, err := s.models()
	if err != nil {
		return err
	}
	migration, err := s.nextMigration(f.Table)
	if err != nil {
		return err
	}
	if err := s.render(f, map[string]string{
		"migration.sql": migration,
		"queries.sql":   "db/queries/" + f.Table + ".sql",
	}); err != nil {
		return err
	}
	if err := s.SQLC(ctx); err != nil {
		return err
	}
	after, err := s.models()
	if err != nil {
		return err
	}
	for _, name := range after {
		if !slices.Contains(before, name) {
			f.Model = name
		}
	}
	if f.Model == "" {
		return fmt.Errorf("sqlc made no type for the table %s", f.Table)
	}

	if err := s.write(f); err != nil {
		return err
	}
	for _, step := range []func(context.Context) error{s.Format, s.OpenAPI, s.Check} {
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

// write adds everything but the SQL, once the row's type is known.
func (s *Stage) write(f feature) error {
	if err := s.render(f, f.files()); err != nil {
		return err
	}
	return s.wire(f)
}

// files is where each template goes.
func (f feature) files() map[string]string {
	out := map[string]string{
		"module.go":      "internal/" + f.Package + "/" + f.Package + ".go",
		"actions.go":     "internal/" + f.Package + "/actions.go",
		"module_test.go": "internal/" + f.Package + "/" + f.Package + "_test.go",
		"README.md":      "internal/" + f.Package + "/README.md",
		"routes.go":      "internal/server/api/" + f.Package + ".go",
		"routes_test.go": "internal/server/" + f.Package + "_test.go",
		"Page.tsx":       "frontend/src/features/" + f.Path + "/" + f.Plural + "Page.tsx",
		"Form.tsx":       "frontend/src/features/" + f.Path + "/" + f.One + "Form.tsx",
		"spec.ts":        "frontend/e2e/" + f.Path + ".spec.ts",
	}
	if f.CanChange() {
		out["voter.go"] = "internal/" + f.Package + "/voter.go"
	}
	if len(f.OfType(Chosen)) > 0 {
		out["words.ts"] = "frontend/src/features/" + f.Path + "/words.ts"
	}
	return out
}

func (s *Stage) render(f any, files map[string]string) error {
	for name, path := range files {
		var out strings.Builder
		if err := templates.ExecuteTemplate(&out, name+".tmpl", f); err != nil {
			return err
		}
		if err := s.Create(path, out.String()); err != nil {
			return err
		}
	}
	return nil
}

func (s *Stage) feature(spec Spec) (feature, error) {
	f := feature{names: newNames(spec), Spec: spec, Title: spec.Title}
	module, err := s.module()
	if err != nil {
		return f, err
	}
	f.Module = module
	f.addFields(spec.Fields)

	seed, err := s.Read("internal/cli/db_seed.go")
	if err != nil {
		return f, err
	}
	f.People = []person{{Sees: spec.View == everyone, Description: "someone with no role"}}
	for _, r := range domain.Roles {
		p := person{Role: string(r), Description: "the " + string(r)}
		p.Sees = spec.sees(p.Role)
		p.Adds = holds(r, spec.Create)
		p.Edits, p.Deletes = f.Edits().any(r), f.Deletes().any(r)
		p.HasSample = strings.Contains(seed, `"`+p.Role+`@example.com"`)
		f.People = append(f.People, p)
	}
	return f, nil
}

// module is the project's name, from go.mod.
func (s *Stage) module() (string, error) {
	mod, err := s.Read("go.mod")
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(mod, "\n")
	module, ok := strings.CutPrefix(strings.TrimSpace(first), "module ")
	if !ok {
		return "", errors.New("go.mod does not start with the module's name")
	}
	return module, nil
}

func (f *feature) addFields(given []Field) {
	for _, x := range given {
		f.Fields = append(f.Fields, field{x, goName(x.Name), jsonName(x.Name)})
	}
}

var (
	madeType  = regexp.MustCompile(`(?m)^type (\w+) struct`)
	migration = regexp.MustCompile(`^([0-9]+)_`)
)

// models are the types sqlc made of the tables.
func (s *Stage) models() ([]string, error) {
	text, err := s.Read("internal/store/models.go")
	var out []string
	for _, m := range madeType.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out, err
}

func (s *Stage) nextMigration(name string) (string, error) {
	files, err := filepath.Glob(filepath.Join(s.Dir, "db/migrations/*.sql"))
	last := 0
	for _, file := range files {
		if m := migration.FindStringSubmatch(filepath.Base(file)); m != nil {
			n, _ := strconv.Atoi(m[1])
			last = max(last, n)
		}
	}
	return fmt.Sprintf("db/migrations/%05d_%s.sql", last+1, name), err
}

// wire adds the lines that make the feature part of the app, each above the
// comment that marks the place.
func (s *Stage) wire(f feature) error {
	const (
		app    = "internal/app/app.go"
		routes = "internal/server/api/api.go"
		arch   = "internal/arch_test.go"
		pages  = "frontend/src/routes/index.tsx"
		menu   = "frontend/src/components/layout/menu.ts"
	)
	above := func(file, mark, line string) Edit {
		mark = "// make feature adds " + mark + " above this line."
		return Edit{File: file, Old: mark, New: line + "\n" + mark}
	}
	deps := "db"
	if f.Has("files") {
		deps = "db, a.Files"
	}
	edits := []Edit{
		{
			File: app,
			Old:  "\t\"" + f.Module + "/internal/postgres\"\n",
			New: "\t\"" + f.Module + "/internal/" + f.Package + "\"\n\t\"" + f.Module +
				"/internal/postgres\"\n",
		},
		above(app, "a field", f.Plural+" *"+f.Package+"."+f.Plural),
		above(app, "tables", f.Package+".Tables,"),
		above(app, "a module", "a."+f.Plural+" = "+f.Package+".New("+deps+")"),
		above(routes, "routes", "h."+f.Routes+"(),"),
		above(arch, "a name", strconv.Quote(f.Package)+","),
		above(
			pages,
			"a page",
			fmt.Sprintf(
				"{ path: '%s', ...page(async () => (await import('@/features/%s/%sPage')).%sPage) },",
				f.Path,
				f.Path,
				f.Plural,
				f.Plural,
			),
		),
		above(
			menu,
			"a page",
			fmt.Sprintf(
				"{ to: '/app/%s', needs: '%s', label: '%s', icon: FolderOpen },",
				f.Path,
				f.ListOp,
				f.Title,
			),
		),
	}
	icons, err := s.Read(menu)
	if err != nil {
		return err
	}
	if !strings.Contains(icons, "  FolderOpen,\n") {
		edits = append(edits, Edit{
			File: menu,
			Old:  "  type LucideIcon,\n} from 'lucide-react'",
			New:  "  FolderOpen,\n  type LucideIcon,\n} from 'lucide-react'",
		})
	}
	return s.Edit(edits...)
}
