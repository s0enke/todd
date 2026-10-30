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

// A green -> green test edit (Q56) loses a mutant the tests after it miss
// and the tests before it detected.
func TestRefactorTests(t *testing.T) {
	a3 := lang.Mutant{File: "a.go", Line: 3, Mutator: "arithmetic/base"}
	a9 := lang.Mutant{File: "a.go", Line: 9, Mutator: "branch/if"}
	b1 := lang.Mutant{File: "b.go", Line: 1, Mutator: "statement/remove"}
	allow := Verdict{Verdict: "allow", Cause: "refactor", After: "green"}
	for _, c := range []struct {
		name        string
		missed, was map[lang.Mutant]bool
		want        Verdict
	}{
		{"none missed", nil, map[lang.Mutant]bool{a3: true}, allow},
		{"missed ones are old survivors", map[lang.Mutant]bool{b1: true}, map[lang.Mutant]bool{a3: true, b1: false}, allow},
		{"one lost", map[lang.Mutant]bool{a9: true}, map[lang.Mutant]bool{a9: true}, Verdict{
			Verdict: "deny", Cause: "test-weakened",
			Reason: "after this test edit the tests no longer detect a.go:9 branch/if: keep the checks that detected these mutants",
		}},
		{"two lost, in order", map[lang.Mutant]bool{a9: true, a3: true, b1: true}, map[lang.Mutant]bool{a3: true, a9: true}, Verdict{
			Verdict: "deny", Cause: "test-weakened",
			Reason: "after this test edit the tests no longer detect a.go:3 arithmetic/base, a.go:9 branch/if: keep the checks that detected these mutants",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := RefactorTests(c.missed, c.was); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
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
