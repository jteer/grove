package worktree

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jteer/grove/internal/git"
	"github.com/jteer/grove/internal/ui"
)

// New creates a new worktree under .worktrees/, optionally incorporating hint
// into the branch name. Pass installDeps=true to run the project's dependency
// install command after creation. Prints the worktree path to stdout so the
// shell wrapper can cd into it.
func New(hint string, installDeps bool) error {
	repoRoot, err := git.FindRepoRoot()
	if err != nil {
		return err
	}

	branch := generateBranchName(hint)
	slug := strings.TrimPrefix(branch, "wt/")
	wtPath := filepath.Join(repoRoot, WorktreeDirName, slug)

	ui.Headf("Creating worktree")
	ui.Infof("repo:   %s", repoRoot)
	ui.Infof("branch: %s", branch)
	ui.Infof("path:   %s", wtPath)
	fmt.Fprintln(os.Stderr)

	if err := EnsureGitignore(repoRoot); err != nil {
		ui.Warnf("could not update .gitignore: %v", err)
	}

	if err := git.Run(repoRoot, "git", "worktree", "add", wtPath, "-b", branch); err != nil {
		return fmt.Errorf("git worktree add: %w", err)
	}

	if err := copyIncludeFiles(repoRoot, wtPath); err != nil {
		ui.Warnf("include files: %v", err)
	}

	if installDeps {
		if err := runDepsSetup(wtPath); err != nil {
			ui.Warnf("deps setup: %v", err)
		}
	}

	fmt.Fprintln(os.Stderr)
	ui.Headf("Ready! ✓")
	ui.Dimf("  branch: %s", branch)
	ui.Dimf("  path:   %s", wtPath)
	fmt.Fprintln(os.Stderr)

	// Print path to stdout — shell wrapper uses this to cd.
	fmt.Println(wtPath)
	return nil
}

func generateBranchName(hint string) string {
	stamp := time.Now().Format("0102-1504") // MMDD-HHmm
	if hint != "" {
		return "wt/" + stamp + "-" + sanitize(hint)
	}
	b := make([]byte, 2)
	rand.Read(b)
	return "wt/" + stamp + "-" + hex.EncodeToString(b)
}

func copyIncludeFiles(repoRoot, wtPath string) error {
	includePath := filepath.Join(repoRoot, IncludeFileName)
	data, err := os.ReadFile(includePath)
	if err != nil {
		// No include file — try .env as a sensible default.
		envSrc := filepath.Join(repoRoot, ".env")
		if _, err2 := os.Stat(envSrc); err2 == nil {
			if err3 := copyFile(envSrc, filepath.Join(wtPath, ".env")); err3 == nil {
				ui.Infof("Copied .env")
			}
		}
		return nil
	}

	ui.Infof("Processing .worktreeinclude")
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		matches, err := filepath.Glob(filepath.Join(repoRoot, line))
		if err != nil || len(matches) == 0 {
			ui.Warnf("no match for include pattern: %s", line)
			continue
		}

		for _, src := range matches {
			rel, _ := filepath.Rel(repoRoot, src)
			dst := filepath.Join(wtPath, rel)
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				continue
			}
			if err := copyFile(src, dst); err != nil {
				ui.Warnf("copy %s: %v", rel, err)
			} else {
				ui.Infof("Copied %s", rel)
			}
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, info.Mode())
}

type depSetup struct {
	marker  string
	lockFor map[string][]string
	def     []string
}

func runDepsSetup(wtPath string) error {
	setups := []depSetup{
		{
			marker: "package.json",
			lockFor: map[string][]string{
				"yarn.lock":         {"yarn", "install", "--frozen-lockfile"},
				"pnpm-lock.yaml":    {"pnpm", "install", "--frozen-lockfile"},
				"package-lock.json": {"npm", "ci"},
			},
			def: []string{"npm", "install"},
		},
		{
			marker: "go.mod",
			def:    []string{"go", "mod", "download"},
		},
		{
			marker: "Cargo.toml",
			def:    []string{"cargo", "fetch"},
		},
		{
			marker: "uv.lock",
			def:    []string{"uv", "sync"},
		},
		{
			marker: "pyproject.toml",
			lockFor: map[string][]string{
				"uv.lock": {"uv", "sync"},
			},
			def: nil,
		},
		{
			marker: "requirements.txt",
			def:    []string{"pip", "install", "-r", "requirements.txt"},
		},
	}

	for _, s := range setups {
		if _, err := os.Stat(filepath.Join(wtPath, s.marker)); err != nil {
			continue
		}

		cmd := s.def
		for lock, lockCmd := range s.lockFor {
			if _, err := os.Stat(filepath.Join(wtPath, lock)); err == nil {
				cmd = lockCmd
				break
			}
		}
		if cmd == nil {
			continue
		}

		if _, err := exec.LookPath(cmd[0]); err != nil {
			ui.Warnf("skipping deps (%s not found): %s", cmd[0], strings.Join(cmd, " "))
			continue
		}

		ui.Infof("Running: %s", strings.Join(cmd, " "))
		c := exec.Command(cmd[0], cmd[1:]...)
		c.Dir = wtPath
		c.Stdout = os.Stderr
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(cmd, " "), err)
		}
		return nil // only run first matching setup
	}
	return nil
}
