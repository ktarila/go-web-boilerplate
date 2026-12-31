package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/scaffold"
)

// What this project is called before it is renamed. In this file projectInit
// changes only the imports, so a second run still knows what it was looking for.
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

// preset takes out of a copy of the project what an application starts without.
type preset func(*scaffold.Stage) error

// presets are the choices of application to start from. full is all of it.
var presets = map[string]preset{"full": nil}

// templateOnly is what only the boilerplate itself needs: a clone that has been
// made someone's own does not have it.
var templateOnly = []string{
	".github/workflows/template.yml",
	"internal/cli/project_init_cms",
	"internal/cli/project_init_cms.go",
	"internal/cli/project_init_presets_test.go",
	"internal/cli/project_init_standard.go",
}

func projectInitCmd(a *App) *cobra.Command {
	var from string
	var dryRun bool
	c := &cobra.Command{
		Use:   "project:init MODULE NAME",
		Short: "Make a clone your own: rename the module, the app and its local database",
		Long: "Renames the Go module, what the app calls itself, and the local database, bucket and\n" +
			"containers, so that two projects started from this one share none of them. A clone's\n" +
			"git history is replaced by one commit, with no remote.\n" +
			"Run it once, in the project's folder, straight after cloning.\n\n" +
			"The full preset keeps everything, with the example feature. The cms preset leaves the\n" +
			"example out: its code, its table, its settings and its sample data. The standard\n" +
			"preset leaves out the website too, so / leads to the app or to signing in.",
		Example: "  app project:init github.com/you/shop \"Shop\"\n" +
			"  app project:init --preset cms --dry-run github.com/you/shop \"Shop\"",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			module, name := args[0], strings.TrimSpace(args[1])
			names := slices.Sorted(maps.Keys(presets))
			if err := canInit(".", module, name); err != nil {
				return err
			}
			change, known := presets[from]
			if !known {
				return fmt.Errorf(
					"there is no preset called %q; there are %s",
					from,
					strings.Join(names, ", "),
				)
			}
			done, err := a.startProject(cmd.Context(), change, module, name, dryRun)
			if err != nil {
				return err
			}
			if dryRun {
				a.Success(
					"%s would be %s, in %d files. Its local database would be %s. Nothing was changed.",
					oldName,
					name,
					done.files,
					done.database,
				)
				return nil
			}
			a.Success(
				"%s is now %s, in %d files. Its local database is %s.",
				oldName,
				name,
				done.files,
				done.database,
			)
			history, err := ownHistory(cmd.Context(), ".", name, from)
			if err != nil {
				return fmt.Errorf("the project is renamed, but git is not set up: %w", err)
			}
			fmt.Fprintln(a.Out, history)
			if _, err := os.Stat(".env"); err == nil {
				fmt.Fprintln(
					a.Out,
					"Your .env is from before: delete it, and make setup writes a new one.",
				)
			}
			a.Next("make setup", "make db-seed", "make dev")
			return nil
		},
	}
	c.Flags().StringVar(
		&from,
		"preset",
		"full",
		"what to start with: full, cms for no example feature, or standard for no website either",
	)
	c.Flags().BoolVar(&dryRun, "dry-run", false, "show what would change, and change nothing")
	return c
}

// startProject renames the project here, after a preset has taken out what it
// leaves out. All of it is or none: a preset is worked out in a copy.
func (a *App) startProject(
	ctx context.Context,
	change preset,
	module, name string,
	dryRun bool,
) (renamed, error) {
	if change == nil && !dryRun {
		done, err := projectInit(".", module, name)
		if err != nil {
			return done, err
		}
		for _, file := range templateOnly {
			err = errors.Join(err, os.RemoveAll(file))
		}
		return done, err
	}

	if change != nil {
		if err := committed(ctx, "."); err != nil {
			return renamed{}, err
		}
	}
	stage, err := scaffold.NewStage(".")
	if err != nil {
		return renamed{}, err
	}
	defer stage.Close()
	var diff bytes.Buffer // without the new name, which is in almost every file
	finished := func(bool) {}
	if change != nil {
		stage.Progress, finished = a.progress("Generating and checking the code, in a copy…")
	}
	done, err := a.changeCopy(ctx, stage, change, module, name, &diff)
	finished(err == nil)
	if err != nil {
		return done, err
	}
	if dryRun {
		_, err := diff.WriteTo(a.Out)
		return done, err
	}
	changes, err := stage.Changes()
	if err != nil {
		return done, err
	}
	return done, stage.Apply(changes)
}

// changeCopy applies the preset, if there is one, and the new name to the copy. It writes
// what the preset changed to diff.
func (a *App) changeCopy(
	ctx context.Context,
	stage *scaffold.Stage,
	change preset,
	module, name string,
	diff io.Writer,
) (renamed, error) {
	if change != nil {
		if err := a.applyPreset(ctx, stage, change, diff); err != nil {
			return renamed{}, err
		}
	}
	for _, file := range templateOnly {
		if stage.Has(file) {
			if err := stage.Remove(file); err != nil {
				return renamed{}, err
			}
		}
	}
	done, err := projectInit(stage.Dir, module, name)
	if err != nil {
		return done, err
	}
	if change != nil {
		// A longer name may need its line broken.
		if err := errors.Join(stage.Format(ctx), stage.Check(ctx)); err != nil {
			return done, fmt.Errorf("nothing was changed: %w", err)
		}
	}
	return done, nil
}

func (a *App) applyPreset(
	ctx context.Context,
	stage *scaffold.Stage,
	change preset,
	diff io.Writer,
) error {
	if err := stage.Ready(); err != nil {
		return err
	}
	if err := change(stage); err != nil {
		return err
	}
	for _, step := range []func(context.Context) error{
		stage.SQLC,
		stage.OpenAPI,
		stage.Format,
	} {
		if err := step(ctx); err != nil {
			return fmt.Errorf("nothing was changed: %w", err)
		}
	}
	changes, err := stage.Changes()
	if err != nil {
		return err
	}
	return stage.Diff(diff, changes, coloured(a.Out))
}

// committed refuses a project with changes of its own: a preset is for a clone
// as it came, and what it deletes has to be there to get back.
func committed(ctx context.Context, dir string) error {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return nil // downloaded, not cloned
	}
	status := exec.CommandContext(ctx, "git", "status", "--porcelain")
	status.Dir = dir
	out, err := status.Output()
	if err != nil {
		return fmt.Errorf("ask git what has changed: %w", err)
	}
	if len(out) > 0 {
		return fmt.Errorf(
			"a preset is for a fresh clone, and this one has changes; commit or undo them first:\n%s",
			strings.TrimRight(string(out), "\n"),
		)
	}
	return nil
}

type renamed struct {
	files    int
	database string
}

// canInit says why a project cannot be renamed to this, or nil.
func canInit(dir, module, name string) error {
	if !goodModule.MatchString(module) {
		return fmt.Errorf("%q is not a module path, such as github.com/you/shop", module)
	}
	if !goodName.MatchString(name) || len(slugOf(name)) < 2 {
		return fmt.Errorf(
			"%q will not do as a name: use letters, numbers and spaces, 40 at most",
			name,
		)
	}
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !strings.HasPrefix(string(mod), "module "+oldModule+"\n") {
		return errors.New(
			"go.mod here does not name " + oldModule + ": this clone has been renamed already",
		)
	}
	return nil
}

func slugOf(name string) string {
	return strings.Trim(notWord.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// withoutPresets is the README without how to choose a preset, which is done.
func withoutPresets(readme string) string {
	before, rest, found := strings.Cut(readme, "make init MODULE=")
	line, after, _ := strings.Cut(rest, "\n")
	note := strings.Index(line, "#")
	if !found || note < 0 {
		return readme
	}
	setup := fmt.Sprintf(
		"%-*s# once, on each machine\n",
		note+len("make init MODULE="),
		"make setup",
	)
	start := strings.Index(after, "The preset determines")
	end := strings.Index(after, "The application is available")
	if start < 0 || end < start {
		return readme
	}
	return before + setup + after[:start] + after[end:]
}

func projectInit(dir, module, name string) (renamed, error) {
	if err := canInit(dir, module, name); err != nil {
		return renamed{}, err
	}
	slug := slugOf(name)
	if slug[0] <= '9' {
		slug = "app-" + slug // Postgres wants a letter first
	}
	database := strings.ReplaceAll(slug, "-", "_")

	everywhere := strings.NewReplacer(oldModule, module, oldProject, slug, oldName, name)
	imports := strings.NewReplacer(oldModule+"/internal/", module+"/internal/")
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
		"deploy/server/site.conf": strings.NewReplacer("NAME=app\n", "NAME="+database+"\n"),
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
			case ".git", "node_modules", "backups", "bin", "tmp", "dist", "swagger":
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !d.Type().IsRegular() || rel == ".env" {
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
		if strings.HasPrefix(rel, "internal/cli/project_init") {
			text = imports.Replace(text)
		} else {
			text = everywhere.Replace(text)
		}
		if rel == "README.md" {
			text = withoutPresets(text)
		}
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
