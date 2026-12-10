package judge

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The changed-files hint names those upstream delivered when its base
// under the last green moved (#1254).
func TestChangedHintNamesUpstreamMoved(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestA"}: false}}
	after := State{Result: lang.Green, ChangedSinceLastGreen: []string{"a.go", "b.go"}, UpstreamMoved: []string{"a.go"}}

	o := Transition(lang.Test, before, after)

	want := ". Changed since the last green (also by git: merge, checkout): a.go, b.go; delivered by upstream: a.go"
	if o.Verdict.Cause != "test-passes" || !strings.HasSuffix(o.Verdict.Reason, want) {
		t.Errorf("got %+v, want test-passes ending %q", o.Verdict, want)
	}
}
