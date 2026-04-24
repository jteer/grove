package worktree

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var branchPattern = regexp.MustCompile(`^wt/\d{4}-\d{4}-[a-z0-9-]+$`)
var hexSuffixPattern = regexp.MustCompile(`^wt/\d{4}-\d{4}-[0-9a-f]{4}$`)

func TestGenerateBranchName_WithHint(t *testing.T) {
	name := generateBranchName("my feature")
	if !branchPattern.MatchString(name) {
		t.Errorf("branch %q doesn't match expected pattern", name)
	}
	if !strings.Contains(name, "my-feature") {
		t.Errorf("branch %q should contain sanitized hint 'my-feature'", name)
	}
}

func TestGenerateBranchName_WithoutHint(t *testing.T) {
	name := generateBranchName("")
	if !hexSuffixPattern.MatchString(name) {
		t.Errorf("branch without hint %q doesn't match hex pattern", name)
	}
}

func TestGenerateBranchName_Prefix(t *testing.T) {
	for _, hint := range []string{"", "auth", "fix bug"} {
		name := generateBranchName(hint)
		if !strings.HasPrefix(name, "wt/") {
			t.Errorf("branch %q missing wt/ prefix", name)
		}
	}
}

func TestCopyFile_ContentAndPermissions(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src.txt")
	dst := filepath.Join(t.TempDir(), "dst.txt")
	content := []byte("hello grove")
	if err := os.WriteFile(src, content, 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(content) {
		t.Errorf("content = %q, want %q", got, content)
	}
	info, _ := os.Stat(dst)
	if info.Mode() != 0600 {
		t.Errorf("mode = %v, want 0600", info.Mode())
	}
}

func TestCopyFile_MissingSrc(t *testing.T) {
	err := copyFile("/nonexistent/path", filepath.Join(t.TempDir(), "dst"))
	if err == nil {
		t.Error("expected error for missing src")
	}
}

func TestCopyIncludeFiles_FallbackToEnv(t *testing.T) {
	repoRoot := t.TempDir()
	wtPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoRoot, ".env"), []byte("SECRET=1"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyIncludeFiles(repoRoot, wtPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(wtPath, ".env")); err != nil {
		t.Error(".env not copied to worktree")
	}
}

func TestCopyIncludeFiles_NoEnvNoInclude(t *testing.T) {
	repoRoot := t.TempDir()
	wtPath := t.TempDir()
	if err := copyIncludeFiles(repoRoot, wtPath); err != nil {
		t.Fatal(err)
	}
}

func TestCopyIncludeFiles_WithIncludeFile(t *testing.T) {
	repoRoot := t.TempDir()
	wtPath := t.TempDir()
	for _, f := range []string{".env", ".env.local"} {
		if err := os.WriteFile(filepath.Join(repoRoot, f), []byte("X=1"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	include := ".env\n.env.local\n# comment\n\n"
	if err := os.WriteFile(filepath.Join(repoRoot, IncludeFileName), []byte(include), 0644); err != nil {
		t.Fatal(err)
	}
	if err := copyIncludeFiles(repoRoot, wtPath); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{".env", ".env.local"} {
		if _, err := os.Stat(filepath.Join(wtPath, f)); err != nil {
			t.Errorf("%s not copied", f)
		}
	}
}

func TestCopyIncludeFiles_CommentsAndBlankLinesIgnored(t *testing.T) {
	repoRoot := t.TempDir()
	wtPath := t.TempDir()
	include := "# this is a comment\n\n   \n"
	if err := os.WriteFile(filepath.Join(repoRoot, IncludeFileName), []byte(include), 0644); err != nil {
		t.Fatal(err)
	}
	if err := copyIncludeFiles(repoRoot, wtPath); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(wtPath)
	if len(entries) != 0 {
		t.Errorf("expected empty worktree, got %d files", len(entries))
	}
}

func TestCopyIncludeFiles_GlobPattern(t *testing.T) {
	repoRoot := t.TempDir()
	wtPath := t.TempDir()
	for _, f := range []string{"secret.a", "secret.b", "other.txt"} {
		if err := os.WriteFile(filepath.Join(repoRoot, f), []byte("data"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	include := "secret.*\n"
	if err := os.WriteFile(filepath.Join(repoRoot, IncludeFileName), []byte(include), 0644); err != nil {
		t.Fatal(err)
	}
	if err := copyIncludeFiles(repoRoot, wtPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(wtPath, "secret.a")); err != nil {
		t.Error("secret.a not copied")
	}
	if _, err := os.Stat(filepath.Join(wtPath, "secret.b")); err != nil {
		t.Error("secret.b not copied")
	}
	if _, err := os.Stat(filepath.Join(wtPath, "other.txt")); err == nil {
		t.Error("other.txt should not be copied")
	}
}
