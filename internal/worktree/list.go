package worktree

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jteer/grove/internal/git"
	"github.com/jteer/grove/internal/ui"
)

type worktreeEntry struct {
	path   string
	branch string
	head   string
	main   bool
}

// List prints all active worktrees and any archives to stderr.
func List() error {
	repoRoot, err := git.FindRepoRoot()
	if err != nil {
		return err
	}

	out, err := git.Output(repoRoot, "git", "worktree", "list", "--porcelain")
	if err != nil {
		return err
	}

	entries := parseWorktreePorcelain(out)
	cwd, _ := os.Getwd()

	ui.Headf("Worktrees for %s", filepath.Base(repoRoot))
	fmt.Fprintln(os.Stderr)

	for _, e := range entries {
		marker := "  "
		if filepath.Clean(e.path) == filepath.Clean(cwd) {
			marker = ui.Green + "▶ " + ui.Reset
		}

		label := e.branch
		switch {
		case e.main:
			label = ui.Cyan + "(main)" + ui.Reset
		case e.branch == "":
			label = ui.Dim + "(detached)" + ui.Reset
		}

		fmt.Fprintf(os.Stderr, "%s%s  %s  %s\n",
			marker,
			ui.Bold+filepath.Base(e.path)+ui.Reset,
			ui.Dim+e.head+ui.Reset,
			label,
		)
	}
	fmt.Fprintln(os.Stderr)

	// Show archives if any.
	archiveBase := filepath.Join(repoRoot, ArchiveDirName)
	archived, _ := os.ReadDir(archiveBase)
	if len(archived) > 0 {
		ui.Dimf("Archives (%s):", archiveBase)
		for _, e := range archived {
			ui.Dimf("  %s", e.Name())
		}
		fmt.Fprintln(os.Stderr)
	}

	return nil
}

func parseWorktreePorcelain(out string) []worktreeEntry {
	var entries []worktreeEntry
	var cur worktreeEntry

	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			if cur.path != "" {
				entries = append(entries, cur)
			}
			cur = worktreeEntry{path: strings.TrimPrefix(line, "worktree ")}
		case strings.HasPrefix(line, "HEAD "):
			h := strings.TrimPrefix(line, "HEAD ")
			if len(h) > 8 {
				h = h[:8]
			}
			cur.head = h
		case strings.HasPrefix(line, "branch "):
			cur.branch = strings.TrimPrefix(line, "branch refs/heads/")
		case line == "bare":
			cur.main = true
		}
	}
	if cur.path != "" {
		entries = append(entries, cur)
	}
	return entries
}
