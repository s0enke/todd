package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// A committed-content allow tells the agent what the check said and that
// the last green did not move (#1575, roborev 1774): its reason is in the
// hint, on its own line.
func TestAllowHintNamesWhatTheCheckSaidOfCommittedContent(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	v := judge.Verdict{Verdict: "allow", Cause: "committed-content", Reason: "the check said test-passes: x; the last green did not move"}

	got := allowHint(v, nil, t.TempDir())

	if want := "todd allow: committed-content · after: \ntodd: the check said test-passes: x; the last green did not move"; got != want {
		t.Errorf("hint %q, want %q", got, want)
	}
}
