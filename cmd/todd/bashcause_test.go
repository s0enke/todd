package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A put-back's answer starts with its cause code, bash-put-back (Q54),
// as a block and as context.
func TestBashPutBackCarriesItsCauseCode(t *testing.T) {
	for _, event := range []string{"PostToolUse", "PostToolUseFailure"} {
		dir, _ := bashProject(t)

		out := bashCall(t, dir, event, func() {
			fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "broken\n")
			fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "broken\n")
		})

		var got bashPostAnswer
		decode(t, out, &got)
		reason := got.Reason + got.HookSpecificOutput.AdditionalContext
		if code, _, _ := strings.Cut(reason, ": "); code != "bash-put-back" {
			t.Errorf("%s: answer %q, want cause bash-put-back", event, out)
		}
	}
}
