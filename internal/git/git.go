// Package git wraps git subprocess calls used by grove.
package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FindRepoRoot returns the main repo root even when called from inside a worktree.
// It uses --git-common-dir which always points to the shared .git directory.
func FindRepoRoot() (string, error) {
	if _, err := Output(".", "git", "rev-parse", "--git-dir"); err != nil {
		return "", fmt.Errorf("not inside a git repository")
	}

	out, err := Output(".", "git", "rev-parse", "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("not inside a git repository")
	}
	commonDir := strings.TrimSpace(out)

	if !filepath.IsAbs(commonDir) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		commonDir = filepath.Join(cwd, commonDir)
	}

	return filepath.Dir(commonDir), nil
}

// IsWorktree reports whether dir is a linked worktree (its .git is a file, not a dir).
func IsWorktree(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, ".git"))
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// Run executes a command in dir, piping stdout/stderr to os.Stderr.
func Run(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout = os.Stderr
	c.Stderr = os.Stderr
	return c.Run()
}

// Output executes a command and returns its combined stdout.
func Output(dir, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	if dir != "." {
		c.Dir = dir
	}
	out, err := c.Output()
	return string(out), err
}
