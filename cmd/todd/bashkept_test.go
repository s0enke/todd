package main

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A Bash change the tree check keeps says so to Claude (#1545): the
// context names the check's cause, so Claude knows todd judged it.
func TestBashChangeTheTreeCheckKeepsAnswersWithItsCause(t *testing.T) {
	dir, _ := bashProject(t)
	bashGreen(t, dir, bashFiles)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), bashFiles["calc_test.toy"]+"# a note\n")
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), bashFiles["calc.toy"]+"# a note\n")
	})

	var got struct {
		Decision           string
		HookSpecificOutput struct{ HookEventName, AdditionalContext string }
	}
	decode(t, out, &got)
	if got.Decision != "" || got.HookSpecificOutput.HookEventName != "PostToolUse" || got.HookSpecificOutput.AdditionalContext != "todd judged this Bash change: kept, code-unchanged" {
		t.Errorf("answer %q, want the kept change's cause as PostToolUse context", out)
	}
}
