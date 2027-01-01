package internal_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	queryStarts = regexp.MustCompile(`(?m)^-- name: `)
	sqlComment  = regexp.MustCompile(`(?m)^\s*--.*$`)
	changes     = regexp.MustCompile(`(?i)\b(INSERT INTO|UPDATE \w+|DELETE FROM|FOR UPDATE)\b`)
)

// reads is every query in db/queries that only reads.
func reads(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("../db/queries/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no queries: %v", err)
	}
	out := map[string]bool{}
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, query := range queryStarts.Split(string(b), -1)[1:] {
			name, rest, _ := strings.Cut(query, " ")
			_, sql, _ := strings.Cut(rest, "\n")
			if !changes.MatchString(sqlComment.ReplaceAllString(sql, "")) {
				out[name] = true
			}
		}
	}
	return out
}

// looped is the lines of a file on which a loop reads from the database, with the query. A
// comment that starts "In a loop:", on that line or the one above, says why it may.
func looped(files *token.FileSet, file *ast.File, reads map[string]bool) map[int]string {
	allowed := map[int]bool{}
	for _, group := range file.Comments {
		if strings.HasPrefix(group.Text(), "In a loop:") {
			end := files.Position(group.End()).Line
			allowed[end], allowed[end+1] = true, true
		}
	}
	out := map[int]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		var body *ast.BlockStmt
		switch loop := n.(type) {
		case *ast.ForStmt:
			body = loop.Body
		case *ast.RangeStmt:
			body = loop.Body
		default:
			return true
		}
		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			method, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !reads[method.Sel.Name] {
				return true
			}
			if line := files.Position(call.Pos()).Line; !allowed[line] {
				out[line] = method.Sel.Name
			}
			return true
		})
		return true
	})
	return out
}

// A query for each row is the N+1 problem: a list of 500 makes 501 of them. This sees only
// those in the loop itself. The Dev toolbar shows the rest, and the requests of a page.
func TestNoQueryIsInALoop(t *testing.T) {
	known := reads(t)
	err := filepath.WalkDir(".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() == "store" && d.IsDir() {
			return fs.SkipDir
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, name, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for line, query := range looped(files, file, known) {
			t.Errorf(
				"internal/%s:%d runs %s for each turn of a loop: ask for all of them at once,"+
					" with WHERE id = ANY (@ids) or a join, or say why not in a comment: // In a loop: …",
				name,
				line,
				query,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The rule itself, so that TestNoQueryIsInALoop passing means something.
func TestTheLoopRule(t *testing.T) {
	for code, want := range map[string]int{
		"for _, id := range ids { q.GetUser(ctx, id) }":                                1,
		"for { db.Read(ctx, func() { q.GetUser(ctx, id) }) }":                          1,
		"for _, id := range ids { q.SetUser(ctx, id) }":                                0,
		"users := q.GetUser(ctx, ids); for range users { f(users) }":                   0,
		"for _, id := range ids {\n// In a loop: there are two.\nq.GetUser(ctx, id) }": 0,
		"for _, id := range ids {\n// Gets the user.\nq.GetUser(ctx, id) }":            1,
	} {
		files := token.NewFileSet()
		code = "package p\nfunc f() {\n" + code + "\n}"
		file, err := parser.ParseFile(files, "p.go", code, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if got := looped(files, file, map[string]bool{"GetUser": true}); len(got) != want {
			t.Errorf("%s: %v, not %d", code, got, want)
		}
	}
}
