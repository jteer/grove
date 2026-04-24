package worktree

import (
	"testing"
)

func TestParseWorktreePorcelain_Basic(t *testing.T) {
	input := "worktree /repo\nHEAD abc12345def67890\nbranch refs/heads/main\n\nworktree /repo/.worktrees/wt-0423-1530-auth\nHEAD deadbeef12345678\nbranch refs/heads/wt/0423-1530-auth\n\n"
	entries := parseWorktreePorcelain(input)
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].path != "/repo" {
		t.Errorf("first path = %q", entries[0].path)
	}
	if entries[0].head != "abc12345" {
		t.Errorf("first head = %q, want abc12345", entries[0].head)
	}
	if entries[0].branch != "main" {
		t.Errorf("first branch = %q, want main", entries[0].branch)
	}
	if entries[1].branch != "wt/0423-1530-auth" {
		t.Errorf("second branch = %q, want wt/0423-1530-auth", entries[1].branch)
	}
}

func TestParseWorktreePorcelain_BareMain(t *testing.T) {
	input := "worktree /repo\nHEAD abc12345def67890\nbare\n\n"
	entries := parseWorktreePorcelain(input)
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if !entries[0].main {
		t.Error("expected main=true for bare worktree")
	}
}

func TestParseWorktreePorcelain_DetachedHead(t *testing.T) {
	input := "worktree /repo/.worktrees/detached\nHEAD deadbeef12345678\ndetached\n\n"
	entries := parseWorktreePorcelain(input)
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].branch != "" {
		t.Errorf("expected empty branch for detached HEAD, got %q", entries[0].branch)
	}
}

func TestParseWorktreePorcelain_HeadTruncatedTo8(t *testing.T) {
	input := "worktree /repo\nHEAD abcdef1234567890abcdef\nbranch refs/heads/main\n\n"
	entries := parseWorktreePorcelain(input)
	if len(entries) != 1 {
		t.Fatal("expected 1 entry")
	}
	if len(entries[0].head) != 8 {
		t.Errorf("head len = %d, want 8", len(entries[0].head))
	}
	if entries[0].head != "abcdef12" {
		t.Errorf("head = %q, want abcdef12", entries[0].head)
	}
}

func TestParseWorktreePorcelain_ShortHead(t *testing.T) {
	input := "worktree /repo\nHEAD abc\nbranch refs/heads/main\n\n"
	entries := parseWorktreePorcelain(input)
	if len(entries) != 1 {
		t.Fatal("expected 1 entry")
	}
	if entries[0].head != "abc" {
		t.Errorf("short head = %q, want abc", entries[0].head)
	}
}

func TestParseWorktreePorcelain_Empty(t *testing.T) {
	entries := parseWorktreePorcelain("")
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestParseWorktreePorcelain_MultipleWorktrees(t *testing.T) {
	input := "worktree /repo\nHEAD aaaa1111bbbb2222\nbranch refs/heads/main\n\n" +
		"worktree /repo/.worktrees/wt-one\nHEAD cccc3333dddd4444\nbranch refs/heads/wt/one\n\n" +
		"worktree /repo/.worktrees/wt-two\nHEAD eeee5555ffff6666\nbranch refs/heads/wt/two\n\n"
	entries := parseWorktreePorcelain(input)
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
}
