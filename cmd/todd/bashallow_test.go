package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A Bash write the check allows answers as an allowed Write does (#1545):
// the allow's hint goes to Claude as context, the check's log to the user.
func TestBashWriteAllowAnswersWithTheHintAndTheLog(t *testing.T) {
	dir, _ := bashProject(t)
	bashGreen(t, dir, bashFiles)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), bashFiles["calc_test.toy"]+"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n")
	})

	var got struct {
		Decision           string
		SystemMessage      string
		HookSpecificOutput struct{ HookEventName, AdditionalContext string }
	}
	decode(t, out, &got)
	if got.Decision != "" || got.HookSpecificOutput.HookEventName != "PostToolUse" || !strings.HasPrefix(got.HookSpecificOutput.AdditionalContext, "todd allow · tests now: RED (red phase: a test fails after this test edit)") {
		t.Errorf("answer %q, want the allow's hint as PostToolUse context", out)
	}
	if !strings.Contains(got.SystemMessage, `"msg":"check"`) {
		t.Errorf("systemMessage %q, want the check's log", got.SystemMessage)
	}
}
