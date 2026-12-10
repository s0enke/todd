package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test-passes deny names the files changed since the last green (#1246):
// a production file git changed (a merge, a checkout) keeps a removal from
// ending, and the deny shows which.
func TestTestPassesNamesChangedSinceLastGreen(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestA"}: false}}
	after := State{Result: lang.Green, ChangedSinceLastGreen: []string{"internal/covcache/covcache.go", "internal/refactor/refactor.go"}}

	o := Transition(lang.Test, before, after)

	want := ". Changed since the last green (also by git: merge, checkout): internal/covcache/covcache.go, internal/refactor/refactor.go"
	if o.Verdict.Cause != "test-passes" || !strings.HasSuffix(o.Verdict.Reason, want) {
		t.Errorf("got %+v, want test-passes ending %q", o.Verdict, want)
	}
}
