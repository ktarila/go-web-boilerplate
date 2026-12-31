package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// A remote that is the boilerplate, over SSH, HTTPS or from a folder beside this
// one. projectInit leaves this file's names alone, as it does project_init.go's.
var boilerplateRemote = regexp.MustCompile(`(^|[:/])` + oldProject + `(\.git)?/?$`)

// ownHistory gives a renamed clone a history of its own: one commit, and no remote.
// A project with no git gets one too.
//
// It keeps the history it finds, and says why, when that is not only the
// boilerplate's: a repository made from the template on GitHub, a folder inside
// another repository, or a clone holding commits that no remote has.
func ownHistory(ctx context.Context, dir, name, preset string) (string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "Git is not installed, so git was not set up for this project.", nil
	}
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		text := strings.TrimSpace(string(out))
		if err != nil {
			return text, fmt.Errorf("git %s: %w: %s", args[0], err, text)
		}
		return text, nil
	}
	body := fmt.Sprintf("Started from %s with the %s preset.", oldProject, preset)

	info, err := os.Stat(filepath.Join(dir, ".git"))
	switch {
	case err != nil:
		if _, err := git("rev-parse", "--git-dir"); err == nil {
			return "Git is as it was: this folder is inside another repository.", nil
		}
	case !info.IsDir():
		return "Git is as it was: this folder is a worktree of another repository.", nil
	default:
		remotes, err := git("config", "--get-regexp", `^remote\..*\.url$`)
		if err != nil || !hasBoilerplate(remotes) {
			return "Git is as it was: no remote here is " + oldProject + ".", nil
		}
		unpushed, err := git("rev-list", "--count", "--branches", "--not", "--remotes")
		if err != nil {
			return "", err
		}
		stashed, err := git("stash", "list")
		if err != nil {
			return "", err
		}
		if unpushed != "0" || stashed != "" {
			return "Git is as it was: it has commits or stashes that no remote has.", nil
		}
		commit, err := git("rev-parse", "--short", "HEAD")
		if err != nil {
			return "", err
		}
		body = fmt.Sprintf(
			"Started from %s at %s, with the %s preset.",
			oldProject,
			commit,
			preset,
		)
	}

	// Who commits here may be set for this clone alone, which goes with it.
	identity := map[string]string{}
	for _, key := range []string{"user.name", "user.email"} {
		if value, err := git("config", "--local", key); err == nil {
			identity[key] = value
		}
	}
	if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
		return "", err
	}
	if _, err := git("init", "--initial-branch=main"); err != nil {
		return "", err
	}
	for key, value := range identity {
		if _, err := git("config", key, value); err != nil {
			return "", err
		}
	}
	if _, err := git("add", "--all"); err != nil {
		return "", err
	}
	if _, err := git("commit", "--message", "Start "+name, "--message", body); err != nil {
		return "Git starts again, with everything staged, but the commit failed. " +
			"Set user.name and user.email, then: git commit -m \"Start " + name + "\"\n" +
			err.Error(), nil
	}
	return "Git starts again, with one commit: Start " + name + ".", nil
}

// hasBoilerplate reads the lines of git config, each a key and its URL.
func hasBoilerplate(remotes string) bool {
	for line := range strings.Lines(remotes) {
		_, url, _ := strings.Cut(strings.TrimSpace(line), " ")
		if boilerplateRemote.MatchString(url) {
			return true
		}
	}
	return false
}
