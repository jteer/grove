package main

import (
	"testing"
)

func TestParseNewArgs(t *testing.T) {
	tests := []struct {
		args      []string
		wantHint  string
		wantDeps  bool
	}{
		{[]string{}, "", false},
		{[]string{"my-feature"}, "my-feature", false},
		{[]string{"--deps"}, "", true},
		{[]string{"-d"}, "", true},
		{[]string{"-d", "my-feature"}, "my-feature", true},
		{[]string{"my-feature", "--deps"}, "my-feature", true},
		{[]string{"my-feature", "-d"}, "my-feature", true},
		// Second positional arg is ignored (only first taken as hint)
		{[]string{"first", "second"}, "first", false},
		// Flag before and after hint
		{[]string{"--deps", "auth-flow"}, "auth-flow", true},
	}
	for _, tt := range tests {
		hint, deps := parseNewArgs(tt.args)
		if hint != tt.wantHint {
			t.Errorf("parseNewArgs(%v) hint = %q, want %q", tt.args, hint, tt.wantHint)
		}
		if deps != tt.wantDeps {
			t.Errorf("parseNewArgs(%v) deps = %v, want %v", tt.args, deps, tt.wantDeps)
		}
	}
}
