package judge

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestOverImplemented(t *testing.T) {
	if got := OverImplemented(nil); got != (Verdict{Verdict: "allow", Cause: "red", After: "green"}) {
		t.Errorf("no survivors: got %+v, want allow red, after green", got)
	}

	got := OverImplemented([]lang.Mutant{
		{File: "a.go", Line: 9, Mutator: "branch/if"},
		{File: "a.go", Line: 3, Mutator: "numbers/incrementer"},
		{File: "a.go", Line: 3, Mutator: "arithmetic/base"},
	})
	want := "no test detects a.go:3 arithmetic/base, a.go:3 numbers/incrementer, a.go:9 branch/if: delete"
	if got.Verdict != "deny" || got.Cause != "over-implemented" || !strings.Contains(got.Reason, want) {
		t.Errorf("got %+v, want deny over-implemented listing %q", got, want)
	}

	var many []lang.Mutant
	for i := range MaxListed + 2 {
		many = append(many, lang.Mutant{File: "b.go", Line: i + 1, Mutator: "statement/remove"})
	}
	reason := OverImplemented(many).Reason
	last := fmt.Sprintf("b.go:%d statement/remove and 2 more:", MaxListed)
	if !strings.Contains(reason, last) || strings.Contains(reason, fmt.Sprintf("b.go:%d ", MaxListed+1)) {
		t.Errorf("reason %q should list %d survivors, then %q", reason, MaxListed, last)
	}
}

func TestRefactor(t *testing.T) {
	if got := Refactor(nil); got != (Verdict{Verdict: "allow", Cause: "refactor", After: "green"}) {
		t.Errorf("no survivors: got %+v, want allow refactor, after green", got)
	}

	got := Refactor([]lang.Mutant{
		{File: "a.go", Line: 9, Mutator: "branch/if"},
		{File: "a.go", Line: 3, Mutator: "arithmetic/base"},
	})
	want := "no test detects a.go:3 arithmetic/base, a.go:9 branch/if: "
	if got.Verdict != "deny" || got.Cause != "untested-change" || !strings.Contains(got.Reason, want) {
		t.Errorf("got %+v, want deny untested-change listing %q", got, want)
	}
}
