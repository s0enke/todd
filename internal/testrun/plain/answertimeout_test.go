package plain

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A run killed at the test timeout is a problem even if nothing gave an
// error: its map can lack units, so the answer holds none (#1729).
func TestAnswerOfATimeoutWithNoErrorIsAProblem(t *testing.T) {
	t.Parallel()
	only := []lang.Unit{{Package: ".", Test: "test_add"}}

	a := answerOf(nil, nil, nil, true, only, lang.CoverageMap{Units: only})

	if !a.TimedOut || a.Problem == "" || a.Cause != "timeout" || a.Ran != nil || a.Map.Units != nil {
		t.Errorf("got %+v, want only a problem with the cause timeout", a)
	}
}
