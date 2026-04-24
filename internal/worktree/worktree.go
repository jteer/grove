// Package worktree implements grove's core worktree operations.
package worktree

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jteer/grove/internal/ui"
)

const (
	WorktreeDirName = ".worktrees"
	ArchiveDirName  = ".worktrees-archive"
	IncludeFileName = ".worktreeinclude"
)

// EnsureGitignore appends worktree dirs to .gitignore if not already present.
func EnsureGitignore(repoRoot string) error {
	giPath := filepath.Join(repoRoot, ".gitignore")

	content := ""
	if data, err := os.ReadFile(giPath); err == nil {
		content = string(data)
	}

	var toAdd []string
	for _, entry := range []string{".worktrees/", ".worktrees-archive/"} {
		if !strings.Contains(content, entry) {
			toAdd = append(toAdd, entry)
		}
	}
	if len(toAdd) == 0 {
		return nil
	}

	f, err := os.OpenFile(giPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if content != "" && !strings.HasSuffix(content, "\n") {
		f.WriteString("\n")
	}
	f.WriteString("# grove worktrees\n")
	for _, entry := range toAdd {
		f.WriteString(entry + "\n")
	}
	ui.Infof("Updated .gitignore")
	return nil
}

// sanitize converts a hint string into a branch-name-safe slug.
func sanitize(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-':
			b.WriteRune(r)
		case r == ' ' || r == '_':
			b.WriteRune('-')
		}
	}
	result := strings.Trim(b.String(), "-")
	if len(result) > 30 {
		result = result[:30]
	}
	return result
}
