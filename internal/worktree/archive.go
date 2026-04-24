package worktree

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jteer/grove/internal/git"
	"github.com/jteer/grove/internal/ui"
)

// Archive moves the current worktree to .worktrees-archive/ and prints the
// repo root to stdout so the shell wrapper can cd back.
func Archive() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	repoRoot, err := git.FindRepoRoot()
	if err != nil {
		return err
	}

	if filepath.Clean(cwd) == filepath.Clean(repoRoot) {
		return fmt.Errorf("you're in the main repo — nothing to archive")
	}

	if !git.IsWorktree(cwd) {
		return fmt.Errorf("%s doesn't look like a worktree", cwd)
	}

	archiveBase := filepath.Join(repoRoot, ArchiveDirName)
	if err := os.MkdirAll(archiveBase, 0755); err != nil {
		return fmt.Errorf("create archive dir: %w", err)
	}

	slug := filepath.Base(cwd)
	stamp := time.Now().Format("20060102-150405")
	dest := filepath.Join(archiveBase, slug+"-"+stamp)

	ui.Headf("Archiving worktree")
	ui.Infof("from: %s", cwd)
	ui.Infof("to:   %s", dest)

	if err := os.Rename(cwd, dest); err != nil {
		return fmt.Errorf("move worktree: %w", err)
	}

	if err := git.Run(repoRoot, "git", "worktree", "prune"); err != nil {
		ui.Warnf("git worktree prune: %v", err)
	}

	fmt.Fprintln(os.Stderr)
	ui.Infof("Archived ✓  →  %s", dest)
	fmt.Fprintln(os.Stderr)

	fmt.Println(repoRoot)
	return nil
}
