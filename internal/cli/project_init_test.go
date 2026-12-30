package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestACloneIsRenamed(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module "+oldModule+"\n")
	write("internal/a.go", `import "`+oldModule+`/internal/b" // Boilerplate`)
	write(
		"internal/cli/project_init.go",
		`import "`+oldModule+`/internal/b"; const old = "`+oldModule+`"`,
	)
	write("deploy/compose.yml", "name: go-web-boilerplate\nPOSTGRES_USER: app\n")
	write("deploy/server/site.conf", "NAME=app\nDOMAIN=app.example.com\n")
	write("Makefile", "DB       := app\nBUCKET   := app\nAPP      := go run ./cmd/app\n")
	write(".env", "APP_SECRET=Boilerplate")

	if _, err := projectInit(dir, "not a module", "Shop"); err == nil {
		t.Error("a module path with spaces was taken")
	}
	if _, err := projectInit(dir, "example.com/shop", `"; DROP`); err == nil {
		t.Error("a name with quotes was taken")
	}
	done, err := projectInit(dir, "example.com/shop", "My Shop")
	if err != nil || done.files != 6 || done.database != "my_shop" {
		t.Fatalf("%+v, %v", done, err)
	}
	for name, want := range map[string]string{
		"go.mod":        "module example.com/shop\n",
		"internal/a.go": `import "example.com/shop/internal/b" // My Shop`,
		// It has to compile, and to know what it was looking for.
		"internal/cli/project_init.go": `import "example.com/shop/internal/b"; const old = "` +
			oldModule + `"`,
		"deploy/compose.yml":      "name: my-shop\nPOSTGRES_USER: my_shop\n",
		"deploy/server/site.conf": "NAME=my_shop\nDOMAIN=app.example.com\n",
		"Makefile":                "DB       := my_shop\nBUCKET   := my-shop\nAPP      := go run ./cmd/app\n",
		".env":                    "APP_SECRET=Boilerplate", // theirs, and not touched
	} {
		if got, _ := os.ReadFile(filepath.Join(dir, name)); string(got) != want {
			t.Errorf("%s: %q, not %q", name, got, want)
		}
	}
	if _, err := projectInit(dir, "example.com/shop", "My Shop"); err == nil {
		t.Error("it was renamed twice")
	}
}
