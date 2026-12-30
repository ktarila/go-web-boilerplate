package scaffold

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// tree is every file and folder under dir, with what the files say.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		if d.IsDir() {
			out[path] = "folder"
			return nil
		}
		text, err := os.ReadFile(path)
		out[path] = string(text)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func small(t *testing.T) (string, *Stage) {
	t.Helper()
	root := t.TempDir()
	write(t, root, "a.txt", "one\ntwo\n")
	write(t, root, "old/gone.txt", "gone\n")
	write(t, root, "old/deep/gone.txt", "gone\n")
	write(t, root, ".env", "SECRET=x")
	s, err := NewStage(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if err := errors.Join(
		s.Edit(Edit{"a.txt", "two", "three"}),
		s.Remove("old"),
		s.Create("new/b.txt", "new\n"),
	); err != nil {
		t.Fatal(err)
	}
	return root, s
}

func changes(t *testing.T, s *Stage) []Change {
	t.Helper()
	out, err := s.Changes()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAChangeIsShownAndThenMade(t *testing.T) {
	root, s := small(t)
	before := tree(t, root)
	all := changes(t, s)
	var diff bytes.Buffer
	if err := s.Diff(&diff, all, false); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"-two\n+three\n",
		"+new\n",
		"removed old/gone.txt\n",
		"b/new/b.txt",
	} {
		if !strings.Contains(diff.String(), want) {
			t.Errorf("no %q in:\n%s", want, diff.String())
		}
	}
	if !maps.Equal(before, tree(t, root)) {
		t.Fatal("looking changed the project")
	}

	if err := s.Apply(all); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		filepath.Join(root, "a.txt"):     "one\nthree\n",
		filepath.Join(root, "new"):       "folder",
		filepath.Join(root, "new/b.txt"): "new\n",
		filepath.Join(root, ".env"):      "SECRET=x",
	}
	if got := tree(t, root); !maps.Equal(got, want) {
		t.Errorf("%v", got)
	}
}

func TestAProjectThatMovedOnIsLeftAlone(t *testing.T) {
	for name, change := range map[string]func(root string){
		"edited":      func(root string) { write(t, root, "a.txt", "mine") },
		"not touched": func(root string) { write(t, root, "old/gone.txt", "mine") },
		"name taken":  func(root string) { write(t, root, "new/b.txt", "mine") },
	} {
		root, s := small(t)
		all := changes(t, s)
		change(root)
		before := tree(t, root)
		if err := s.Apply(all); !errors.Is(err, ErrMoved) {
			t.Errorf("%s: %v", name, err)
		}
		if !maps.Equal(before, tree(t, root)) {
			t.Errorf("%s: the project was changed", name)
		}
	}
}

// The last file cannot be written, after others were changed, added and removed.
func TestAFailedWriteIsUndone(t *testing.T) {
	root, s := small(t)
	if err := s.Create("zzz.txt", "last"); err != nil {
		t.Fatal(err)
	}
	all := changes(t, s)
	if err := os.Remove(filepath.Join(s.Dir, "zzz.txt")); err != nil {
		t.Fatal(err)
	}
	before := tree(t, root)
	if err := s.Apply(all); err == nil || !strings.Contains(err.Error(), "zzz.txt") {
		t.Fatalf("%v", err)
	}
	if after := tree(t, root); !maps.Equal(before, after) {
		t.Errorf("before %v\nafter %v", before, after)
	}
}

func TestAnEditThatDoesNotFitIsRefused(t *testing.T) {
	_, s := small(t)
	for _, old := range []string{"not there", "e\n"} { // none, and two
		if err := s.Edit(Edit{"a.txt", old, "x"}); err == nil {
			t.Errorf("%q was replaced", old)
		}
	}
	if err := s.Create("a.txt", "x"); err == nil {
		t.Error("a file was written over")
	}
	if err := s.Remove("nothing"); err == nil {
		t.Error("removed what is not there")
	}
}

// Times are kept: make would otherwise think packages are out of date.
func TestTheCopyIsWhatGitWouldKeep(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".gitignore", "/secret\nnode_modules/\n")
	write(t, root, "a.txt", "a")
	write(t, root, "deleted.txt", "d")
	write(t, root, "secret", "s")
	write(t, root, "frontend/node_modules/x/index.js", "x")
	then := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(root, "a.txt"), then, then); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "deleted.txt"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	if err := os.Remove(filepath.Join(root, "deleted.txt")); err != nil {
		t.Fatal(err)
	}
	s, err := NewStage(root)
	if err != nil {
		t.Fatal(err)
	}
	if s.Has("secret") || s.Has("deleted.txt") || !s.Has("frontend/node_modules/x/index.js") {
		t.Error("the copy holds the wrong files")
	}
	if info, err := os.Stat(filepath.Join(s.Dir, "a.txt")); err != nil || !info.ModTime().Equal(then) {
		t.Errorf("%v, %v", info, err)
	}
	if all := changes(t, s); len(all) != 0 {
		t.Errorf("a fresh copy differs: %v", all)
	}
	s.Close()
	if _, err := os.Stat(filepath.Join(root, "frontend/node_modules/x/index.js")); err != nil {
		t.Errorf("closing the copy removed the project's packages: %v", err)
	}
}

// A downloaded project has no git to say what belongs to it.
func TestAProjectWithoutGitKeepsWhatHoldsAFoldersPlace(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"main.go", "frontend/dist/.gitkeep", "frontend/dist/index.js"} {
		path := filepath.Join(root, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, nil, 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	names, err := sources(root)
	if want := []string{"frontend/dist/.gitkeep", "main.go"}; err != nil || !slices.Equal(names, want) {
		t.Errorf("%v, %v, not %v", names, err, want)
	}
}
