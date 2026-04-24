package worktree

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jteer/grove/internal/git"
	"github.com/jteer/grove/internal/ui"
)

// Done removes the current worktree and prints the repo root to stdout so
// the shell wrapper can cd back.
func Done(force bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	repoRoot, err := git.FindRepoRoot()
	if err != nil {
		return err
	}

	if filepath.Clean(cwd) == filepath.Clean(repoRoot) {
		return fmt.Errorf("you're in the main repo, not a worktree — nothing to remove")
	}

	if !git.IsWorktree(cwd) {
		return fmt.Errorf("%s doesn't look like a worktree (no .git file found)", cwd)
	}

	ui.Headf("Removing worktree")
	ui.Infof("path: %s", cwd)

	args := []string{"worktree", "remove", cwd}
	if force {
		args = append(args, "--force")
	}

	if err := git.Run(repoRoot, "git", args...); err != nil {
		return fmt.Errorf("git worktree remove failed: %w\n  hint: use 'grove archive' to save work, or delete manually and run 'git worktree prune'", err)
	}

	fmt.Fprintln(os.Stderr)
	ui.Infof("Worktree removed ✓")
	fmt.Fprintln(os.Stderr)

	fmt.Println(repoRoot)
	return nil
}
