package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

// What this project is called before it is renamed. projectInit leaves this
// file alone, so a second run still knows what it was looking for.
const (
	oldModule  = "github.com/ktarila/go-web-boilerplate"
	oldProject = "go-web-boilerplate"
	oldName    = "Boilerplate"
)

var (
	goodModule = regexp.MustCompile(`^[a-z0-9.\-]+(/[A-Za-z0-9._\-]+)*$`)
	goodName   = regexp.MustCompile(`^[\pL\pN][\pL\pN .&\-]{0,39}$`)
	notWord    = regexp.MustCompile(`[^a-z0-9]+`)
)

func projectInitCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "project:init MODULE NAME",
		Short: "Make a clone your own: rename the module, the app and its local database",
		Long: "Renames the Go module, what the app calls itself, and the local database, bucket and\n" +
			"containers, so that two projects started from this one share none of them.\n" +
			"Run it once, in the project's folder, straight after cloning.",
		Example: "  app project:init github.com/you/shop \"Shop\"",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			done, err := projectInit(".", args[0], strings.TrimSpace(args[1]))
			if err != nil {
				return err
			}
			a.Success(
				"%s is now %s, in %d files. Its local database is %s.",
				oldName,
				args[1],
				done.files,
				done.database,
			)
			if _, err := os.Stat(".env"); err == nil {
				fmt.Fprintln(
					a.Out,
					"Your .env is from before: delete it, and make setup writes a new one.",
				)
			}
			fmt.Fprintln(a.Out, "Next: make setup, make db-seed, make dev")
			return nil
		},
	}
}

type renamed struct {
	files    int
	database string
}

func projectInit(dir, module, name string) (renamed, error) {
	if !goodModule.MatchString(module) {
		return renamed{}, fmt.Errorf("%q is not a module path, such as github.com/you/shop", module)
	}
	slug := strings.Trim(notWord.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if !goodName.MatchString(name) || len(slug) < 2 {
		return renamed{}, fmt.Errorf(
			"%q will not do as a name: use letters, numbers and spaces, 40 at most",
			name,
		)
	}
	if slug[0] <= '9' {
		slug = "app-" + slug // Postgres wants a letter first
	}
	database := strings.ReplaceAll(slug, "-", "_")
	if mod, err := os.ReadFile(filepath.Join(dir, "go.mod")); err != nil ||
		!strings.HasPrefix(string(mod), "module "+oldModule+"\n") {
		return renamed{}, errors.New(
			"go.mod here does not name " + oldModule + ": this clone has been renamed already",
		)
	}

	everywhere := strings.NewReplacer(oldModule, module, oldProject, slug, oldName, name)
	login, newLogin := "://app:app@", "://"+database+":"+database+"@"
	// Where the local database, its user and the bucket are named.
	local := map[string]*strings.Replacer{
		"Makefile": strings.NewReplacer(
			"DB       := app\n",
			"DB       := "+database+"\n",
			"BUCKET   := app\n",
			"BUCKET   := "+slug+"\n",
		),
		".env.example": strings.NewReplacer(
			login,
			newLogin,
			":5440/app?",
			":5440/"+database+"?",
			"BUCKET=app\n",
			"BUCKET="+slug+"\n",
		),
		"deploy/compose.yml": strings.NewReplacer(
			"_DB: app\n",
			"_DB: "+database+"\n",
			"_USER: app\n",
			"_USER: "+database+"\n",
			"_PASSWORD: app\n",
			"_PASSWORD: "+database+"\n",
		),
		"deploy/compose.app.yml": strings.NewReplacer(
			login,
			newLogin,
			":5432/app?",
			":5432/"+database+"?",
			"BUCKET: app\n",
			"BUCKET: "+slug+"\n",
		),
		"frontend/playwright.config.ts": strings.NewReplacer(
			login,
			newLogin,
			":5440/app_e2e",
			":5440/"+database+"_e2e",
			"BUCKET: 'app'",
			"BUCKET: '"+slug+"'",
		),
	}

	done := renamed{database: database}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "bin", "tmp", "dist", "swagger":
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !d.Type().IsRegular() || rel == ".env" || strings.HasPrefix(rel, "internal/cli/project_init") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(raw)
		if r := local[rel]; r != nil {
			text = r.Replace(text)
		}
		text = everywhere.Replace(text)
		if text == string(raw) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		done.files++
		return os.WriteFile(path, []byte(text), info.Mode())
	})
	return done, err
}
