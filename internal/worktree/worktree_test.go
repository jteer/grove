package worktree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello world", "hello-world"},
		{"Auth Refactor", "auth-refactor"},
		{"fix_bug_123", "fix-bug-123"},
		{"special!@#chars", "specialchars"},
		{"this-is-a-very-long-branch-name-that-exceeds-30", "this-is-a-very-long-branch-nam"},
		{"---dashes---", "dashes"},
		{"", ""},
		{"UPPERCASE", "uppercase"},
		{"under_score", "under-score"},
		{"a b c", "a-b-c"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitize(tt.input)
			if got != tt.want {
				t.Errorf("sanitize(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSanitize_MaxLength(t *testing.T) {
	long := strings.Repeat("a", 50)
	got := sanitize(long)
	if len(got) > 30 {
		t.Errorf("sanitize len = %d, want <= 30", len(got))
	}
}

func TestEnsureGitignore_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, ".worktrees/") {
		t.Error("missing .worktrees/ in .gitignore")
	}
	if !strings.Contains(content, ".worktrees-archive/") {
		t.Error("missing .worktrees-archive/ in .gitignore")
	}
}

func TestEnsureGitignore_Idempotent(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err := EnsureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(before) != string(after) {
		t.Error("EnsureGitignore not idempotent — file changed on second call")
	}
}

func TestEnsureGitignore_AppendToExisting(t *testing.T) {
	dir := t.TempDir()
	existing := "node_modules/\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	content := string(data)
	if !strings.Contains(content, "node_modules/") {
		t.Error("existing content removed")
	}
	if !strings.Contains(content, ".worktrees/") {
		t.Error("missing .worktrees/")
	}
}

func TestEnsureGitignore_InsertsNewlineBeforeSection(t *testing.T) {
	dir := t.TempDir()
	// No trailing newline in existing file
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(data), "node_modules/\n") {
		t.Error("expected newline inserted before grove section")
	}
}
