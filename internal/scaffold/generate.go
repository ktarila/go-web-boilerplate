package scaffold

import (
	"context"
	"errors"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// These run the tools themselves, never make: in the copy, a target that
// installs packages would replace the project's own through the link to them.

// Ready reports what has to be fetched before code can be generated.
func (s *Stage) Ready() error {
	for _, name := range fetched {
		if !s.Has(name) {
			return fmt.Errorf("%s is missing: run this with make, which fetches it", name)
		}
	}
	return nil
}

// SQLC generates internal/store from the copy's SQL.
func (s *Stage) SQLC(ctx context.Context) error {
	s.step("Generating the queries")
	return s.run(ctx, ".", filepath.Join(s.Dir, "tools/bin/sqlc"), "generate")
}

// OpenAPI generates the API's description, and the React app's types from it.
func (s *Stage) OpenAPI(ctx context.Context) error {
	s.step("Describing the API")
	if err := s.run(ctx, ".", "go", "run", "./cmd/app", "openapi:dump", "api/openapi.json"); err != nil {
		return err
	}
	return s.run(ctx, "frontend", "npm", "run", "-s", "api:types")
}

// Format lays out the files that differ from the project's, as make fmt does.
func (s *Stage) Format(ctx context.Context) error {
	s.step("Formatting")
	changes, err := s.Changes()
	if err != nil {
		return err
	}
	layout := []string{"run", "./cmd/layout", "-w"}
	prettier := []string{
		"exec",
		"--",
		"prettier",
		"--write",
		"--log-level",
		"warn",
		"--ignore-unknown",
	}
	goFiles, webFiles := false, false
	for _, c := range changes {
		if c.Kind == Removed {
			continue
		}
		if strings.HasSuffix(c.Name, ".go") {
			if err := s.gofmt(c.Name); err != nil {
				return err
			}
			layout, goFiles = append(layout, c.Name), true
		} else if name, ok := strings.CutPrefix(c.Name, "frontend/"); ok {
			prettier, webFiles = append(prettier, name), true
		}
	}
	if goFiles {
		if err := s.run(ctx, ".", "go", layout...); err != nil {
			return err
		}
	}
	if webFiles {
		return s.run(ctx, "frontend", "npm", prettier...)
	}
	return nil
}

// gofmt also puts imports in order, which cmd/layout takes for a change to the code.
func (s *Stage) gofmt(name string) error {
	text, err := s.Read(name)
	if err != nil {
		return err
	}
	out, err := format.Source([]byte(text))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return os.WriteFile(filepath.Join(s.Dir, name), out, s.mode(name))
}

// Check compiles the copy: the Go code with its tests, and the React app.
func (s *Stage) Check(ctx context.Context) error {
	s.step("Compiling and linting")
	var vet, types, lint error
	var wg sync.WaitGroup
	wg.Go(func() { vet = s.run(ctx, ".", "go", "vet", "./...") })
	wg.Go(func() {
		// Not incremental: that would save what it learnt of the copy among the
		// project's packages.
		types = s.run(
			ctx,
			"frontend",
			"npm",
			"exec",
			"--",
			"tsc",
			"-p",
			"tsconfig.app.json",
			"--noEmit",
			"--composite",
			"false",
			"--incremental",
			"false",
		)
	})
	wg.Go(func() { lint = s.run(ctx, "frontend", "npm", "run", "-s", "lint") })
	wg.Wait()
	return errors.Join(vet, types, lint)
}

func (s *Stage) run(ctx context.Context, dir, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = filepath.Join(s.Dir, dir)
	// Without the folder's own path in what it builds, Go can use what it built before.
	cmd.Env = append(os.Environ(), "GOFLAGS="+strings.TrimSpace(os.Getenv("GOFLAGS")+" -trimpath"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"%s %s: %w\n%s",
			filepath.Base(name),
			strings.Join(args, " "),
			err,
			strings.TrimSpace(string(out)),
		)
	}
	return nil
}
