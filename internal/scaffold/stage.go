// Package scaffold changes this project's own source code, for make init and
// make feature. It works on a copy: the change is made there, generated code
// and all, and shown. Only then is it written, all of it or none.
//
// It never opens a database, and never touches .env.
package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// fetched are what make fetches and git ignores. The copy borrows them, as
// they are large and the tools that generate code live there.
var fetched = []string{"frontend/node_modules", "tools/bin"}

// built are folders nobody writes by hand.
var built = []string{
	".git",
	"node_modules",
	"bin",
	"tmp",
	"dist",
	"test-results",
	"playwright-report",
}

// Stage is a copy of the project, to change and look at.
type Stage struct {
	Root string // the project
	Dir  string // the copy
	// Progress, if set, is told what is being done, as some of it takes a while.
	Progress func(step string)
	// was is every file as it was copied, by its path from the root.
	was map[string]file
}

type file struct {
	text []byte
	mode fs.FileMode
}

// NewStage copies the project at root. Close removes the copy.
func NewStage(root string) (*Stage, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	names, err := sources(root)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "scaffold-")
	if err != nil {
		return nil, err
	}
	s := &Stage{Root: root, Dir: dir, was: map[string]file{}}
	if err := s.fill(names); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Stage) step(name string) {
	if s.Progress != nil {
		s.Progress(name)
	}
}

// Close removes the copy.
func (s *Stage) Close() { _ = os.RemoveAll(s.Dir) }

func (s *Stage) fill(names []string) error {
	for _, name := range names {
		from := filepath.Join(s.Root, name)
		info, err := os.Lstat(from)
		if errors.Is(err, fs.ErrNotExist) {
			continue // git still lists a file that was deleted
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		text, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		to := filepath.Join(s.Dir, name)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to, text, info.Mode().Perm()); err != nil {
			return err
		}
		// make and other tools compare times.
		if err := os.Chtimes(to, info.ModTime(), info.ModTime()); err != nil {
			return err
		}
		s.was[name] = file{text, info.Mode().Perm()}
	}
	for _, name := range fetched {
		from, to := filepath.Join(s.Root, name), filepath.Join(s.Dir, name)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(from, to); err != nil {
			return err
		}
	}
	return nil
}

// sources is every file of the project that is not ignored by git, or without
// git every file outside the folders that are built.
func sources(root string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		return walk(root)
	}
	list := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	list.Dir = root
	out, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("list the project's files with git: %w", err)
	}
	names := strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
	slices.Sort(names)
	return slices.Compact(names), nil
}

func walk(root string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && slices.Contains(built, d.Name()) {
				// What holds the folder's place is needed: Go cannot build without
				// frontend/dist to embed.
				keep := filepath.Join(path, ".gitkeep")
				if _, err := os.Stat(keep); err == nil {
					name, err := filepath.Rel(root, keep)
					if err != nil {
						return err
					}
					names = append(names, filepath.ToSlash(name))
				}
				return filepath.SkipDir
			}
			return nil
		}
		name, err := filepath.Rel(root, path)
		if err == nil && d.Type().IsRegular() && d.Name() != ".env" {
			names = append(names, filepath.ToSlash(name))
		}
		return err
	})
	return names, err
}

// Has reports whether the copy has a file or folder.
func (s *Stage) Has(name string) bool {
	_, err := os.Stat(filepath.Join(s.Dir, name))
	return err == nil
}

// Read is a file of the copy.
func (s *Stage) Read(name string) (string, error) {
	text, err := os.ReadFile(filepath.Join(s.Dir, name))
	return string(text), err
}

// Create adds a file to the copy. One that is there already is never replaced.
func (s *Stage) Create(name, text string) error {
	if s.Has(name) {
		return fmt.Errorf("%s is there already", name)
	}
	path := filepath.Join(s.Dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// Remove takes files, or whole folders, out of the copy.
func (s *Stage) Remove(names ...string) error {
	for _, name := range names {
		if !s.Has(name) {
			return fmt.Errorf("%s is not there to remove", name)
		}
		if err := os.RemoveAll(filepath.Join(s.Dir, name)); err != nil {
			return err
		}
	}
	return nil
}

// Edit replaces a piece of a file.
type Edit struct {
	File string
	// Old must be in the file exactly once: a file that has moved on is
	// reported, never guessed at.
	Old string
	New string
}

// Edit makes the edits, in order, in the copy.
func (s *Stage) Edit(edits ...Edit) error {
	var problems []error
	for _, e := range edits {
		text, err := s.Read(e.File)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if n := strings.Count(text, e.Old); n != 1 {
			problems = append(
				problems,
				fmt.Errorf("%s: expected this once, and found it %d times:\n%s", e.File, n, e.Old),
			)
			continue
		}
		path := filepath.Join(s.Dir, e.File)
		text = strings.Replace(text, e.Old, e.New, 1)
		if err := os.WriteFile(path, []byte(text), s.mode(e.File)); err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

// Cut takes out of a file everything from one piece of text up to another, or
// to the end of the file when until is "".
func (s *Stage) Cut(name, from, until string) error {
	text, err := s.Read(name)
	if err != nil {
		return err
	}
	if n := strings.Count(text, from); n != 1 {
		return fmt.Errorf("%s: expected this once, and found it %d times:\n%s", name, n, from)
	}
	start := strings.Index(text, from)
	end := len(text)
	if until != "" {
		length := strings.Index(text[start:], until)
		if length < 0 {
			return fmt.Errorf("%s: this does not follow what is to be cut:\n%s", name, until)
		}
		end = start + length
	}
	return s.Edit(Edit{name, text[start:end], ""})
}

func (s *Stage) mode(name string) fs.FileMode {
	if f, ok := s.was[name]; ok {
		return f.mode
	}
	return 0o644
}

// Change is one file that differs between the project and the copy.
type Change struct {
	Name string
	Kind Kind
}

// Kind is what happens to a file.
type Kind string

// The kinds of change.
const (
	Added   Kind = "new"
	Changed Kind = "changed"
	Removed Kind = "removed"
)

// Changes is what differs, by name.
func (s *Stage) Changes() ([]Change, error) {
	names, err := walk(s.Dir)
	if err != nil {
		return nil, err
	}
	// git may keep files in folders that walk passes over, such as dist/.gitkeep.
	kinds := map[string]Kind{}
	for _, name := range names {
		if _, ok := s.was[name]; !ok {
			kinds[name] = Added
		}
	}
	for name, was := range s.was {
		text, err := os.ReadFile(filepath.Join(s.Dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			kinds[name] = Removed
		} else if err != nil {
			return nil, err
		} else if !bytes.Equal(text, was.text) {
			kinds[name] = Changed
		}
	}
	var out []Change
	for _, name := range slices.Sorted(maps.Keys(kinds)) {
		out = append(out, Change{name, kinds[name]})
	}
	return out, nil
}
