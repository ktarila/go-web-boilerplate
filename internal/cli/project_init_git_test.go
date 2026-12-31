package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWithoutGitARenamedProjectIsToldSo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	said, err := ownHistory(t.Context(), dir, "My Shop", "full")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(said, "not installed") {
		t.Errorf("it said %q", said)
	}
}

func TestARenamedCloneGetsItsOwnHistory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("needs git")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	// A clone as it comes: one commit, which its remote has.
	clone := func(remote string) string {
		t.Helper()
		dir := t.TempDir()
		git(dir, "init", "--initial-branch=main")
		git(dir, "config", "user.name", "Someone")
		git(dir, "config", "user.email", "someone@example.com")
		if err := os.WriteFile(filepath.Join(dir, "a"), []byte("a"), 0o644); err != nil {
			t.Fatal(err)
		}
		git(dir, "add", "--all")
		git(dir, "commit", "--message", "theirs")
		git(dir, "remote", "add", "origin", remote)
		git(dir, "update-ref", "refs/remotes/origin/main", "HEAD")
		return dir
	}
	start := func(dir string) {
		t.Helper()
		if _, err := ownHistory(t.Context(), dir, "My Shop", "full"); err != nil {
			t.Fatal(err)
		}
	}

	for _, remote := range []string{
		"git@github.com:ktarila/" + oldProject + ".git",
		"https://github.com/ktarila/" + oldProject,
		"../" + oldProject,
	} {
		dir := clone(remote)
		start(dir)
		if log := git(dir, "log", "--format=%s"); log != "Start My Shop" {
			t.Errorf("%s: the history is %q", remote, log)
		}
		if remotes := git(dir, "remote"); remotes != "" {
			t.Errorf("%s: still has the remote %s", remote, remotes)
		}
	}

	theirs := clone("git@github.com:you/shop.git")
	start(theirs)
	unpushed := clone("git@github.com:ktarila/" + oldProject + ".git")
	git(unpushed, "commit", "--allow-empty", "--message", "more")
	start(unpushed)
	for dir, want := range map[string]string{theirs: "theirs", unpushed: "more\ntheirs"} {
		if log := git(dir, "log", "--format=%s"); log != want {
			t.Errorf("the history is %q, not %q", log, want)
		}
	}
}
