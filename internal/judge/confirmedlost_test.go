package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var (
	confLost = lang.Mutant{File: "a.go", Line: 5, Mutator: "branch/if"}
	candX    = lang.Mutant{File: "a.go", Line: 2, Mutator: "arithmetic/base"}
	candY    = lang.Mutant{File: "b.go", Line: 9, Mutator: "statement/remove"}
)

// RefactorLost names the one confirmed lost mutant, then the candidates it
// stands for that FirstConfirmed did not run (#549, Q89): no confirmed one is
// a refactor step.
func TestRefactorLost(t *testing.T) {
	if got := RefactorLost([]lang.Mutant{candX, candY}, nil); got != (Verdict{Verdict: "allow", Cause: "refactor", After: "green"}) {
		t.Errorf("none confirmed: got %+v, want allow refactor", got)
	}

	got := RefactorLost([]lang.Mutant{confLost, candX, candY}, []lang.Mutant{confLost})
	want := Verdict{Verdict: "deny", Cause: "test-weakened",
		Reason: "after this test edit the tests no longer detect a.go:5 branch/if (confirmed alone), likely also a.go:2 arithmetic/base, b.go:9 statement/remove: keep the checks that detected these mutants"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	alone := RefactorLost([]lang.Mutant{confLost}, []lang.Mutant{confLost})
	if want := "after this test edit the tests no longer detect a.go:5 branch/if (confirmed alone): keep the checks that detected these mutants"; alone.Reason != want {
		t.Errorf("one candidate: reason %q, want %q", alone.Reason, want)
	}

	one := RefactorLost([]lang.Mutant{confLost, candX}, []lang.Mutant{confLost})
	if want := "after this test edit the tests no longer detect a.go:5 branch/if (confirmed alone), likely also a.go:2 arithmetic/base: keep the checks that detected these mutants"; one.Reason != want {
		t.Errorf("one other candidate: reason %q, want %q", one.Reason, want)
	}
}

// WeakenedLost names the confirmed lost mutant and its candidates, and the
// tests that caught it before the red test edit (Q71, #549).
func TestWeakenedLost(t *testing.T) {
	got := WeakenedLost([]string{"test_add", "test_sub"}, []lang.Mutant{confLost, candX, candY}, []lang.Mutant{confLost})
	want := Verdict{Verdict: "deny", Cause: "test-weakened",
		Reason: "after this test edit no passing test catches a.go:5 branch/if (confirmed alone), likely also a.go:2 arithmetic/base, b.go:9 statement/remove, which test_add, test_sub caught before: keep the check, or change the test once the tree is green"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
