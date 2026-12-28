package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// Diff writes the changes as git shows them. A removed file is only named.
func (s *Stage) Diff(w io.Writer, changes []Change, colour bool) error {
	// Named a and b, so that the diff reads as git's own.
	sides, err := os.MkdirTemp("", "scaffold-diff-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(sides) }()
	if err := errors.Join(
		os.Symlink(s.Root, filepath.Join(sides, "a")),
		os.Symlink(s.Dir, filepath.Join(sides, "b")),
	); err != nil {
		return err
	}
	when := "--color=never"
	if colour {
		when = "--color=always"
	}
	for _, c := range changes {
		if c.Kind == Removed {
			if _, err := fmt.Fprintf(w, "removed %s\n", c.Name); err != nil {
				return err
			}
			continue
		}
		before := "a/" + c.Name
		if c.Kind == Added {
			before = os.DevNull
		}
		diff := exec.Command(
			"git",
			"--no-pager",
			"diff",
			"--no-index",
			"--no-prefix",
			"--no-ext-diff",
			when,
			"--",
			before,
			"b/"+c.Name,
		)
		diff.Dir = sides
		var out, problem bytes.Buffer
		diff.Stdout, diff.Stderr = &out, &problem
		// It exits with 1 when the files differ, as these do.
		var exit *exec.ExitError
		if err := diff.Run(); err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
			return fmt.Errorf("compare %s with git: %w %s", c.Name, err, problem.String())
		}
		if _, err := w.Write(out.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

// ErrMoved means somebody changed the project after it was copied.
var ErrMoved = errors.New("the project changed while this was being prepared; nothing was written")

// Apply makes the changes in the project. If the project is no longer what was
// copied it does nothing, and if a file cannot be written it puts back those
// that were.
func (s *Stage) Apply(changes []Change) error {
	for name, was := range s.was {
		if now, err := os.ReadFile(filepath.Join(s.Root, name)); err != nil || !bytes.Equal(now, was.text) {
			return fmt.Errorf("%w (%s)", ErrMoved, name)
		}
	}
	for _, c := range changes {
		if _, err := os.Lstat(filepath.Join(s.Root, c.Name)); c.Kind == Added && err == nil {
			return fmt.Errorf("%w (%s)", ErrMoved, c.Name)
		}
	}
	for i, c := range changes {
		if err := s.apply(c); err != nil {
			return errors.Join(
				fmt.Errorf("%s could not be written, so nothing was changed: %w", c.Name, err),
				s.undo(changes[:i+1]),
			)
		}
	}
	return nil
}

func (s *Stage) apply(c Change) error {
	path := filepath.Join(s.Root, c.Name)
	if c.Kind == Removed {
		return s.remove(c.Name)
	}
	text, err := os.ReadFile(filepath.Join(s.Dir, c.Name))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return replace(path, text, s.mode(c.Name))
}

func (s *Stage) undo(changes []Change) error {
	var problems []error
	for _, c := range changes {
		path := filepath.Join(s.Root, c.Name)
		was, before := s.was[c.Name]
		if !before {
			if _, err := os.Lstat(path); err == nil {
				problems = append(problems, s.remove(c.Name))
			}
			continue
		}
		if now, err := os.ReadFile(path); err == nil && bytes.Equal(now, was.text) {
			continue
		}
		problems = append(
			problems,
			os.MkdirAll(filepath.Dir(path), 0o755),
			replace(path, was.text, was.mode),
		)
	}
	return errors.Join(problems...)
}

// remove deletes a file of the project, and the folders that leaves empty.
func (s *Stage) remove(name string) error {
	if err := os.Remove(filepath.Join(s.Root, name)); err != nil {
		return err
	}
	for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
		if os.Remove(filepath.Join(s.Root, dir)) != nil { // not empty
			break
		}
	}
	return nil
}

// replace writes a file whole, so that a full disk never leaves half of one.
func replace(path string, text []byte, mode fs.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".scaffold-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // once it is renamed, there is none
	_, err = f.Write(text)
	if err = errors.Join(err, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
