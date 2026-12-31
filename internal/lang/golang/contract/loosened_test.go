package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit inspects the declarations its tests cover (#855): loosening
// the check that caught MaxListed's 10 -> 9 is denied test-weakened, though
// the tests still pass and the edited test runs no line of the const.
// GOFLAGS is cleared, as for the contract rows (#166).
func TestLoosenedConstCheckIsWeakened(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(check string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestList(t *testing.T) {\n\tif n := len(List(make([]int, 20))); " + check + " {\n\t\tt.Fatal(n)\n\t}\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nconst MaxListed = 10\n\nfunc List(xs []int) []int { return xs[:min(len(xs), MaxListed)] }\n",
		"calc/calc_test.go": test("n != 10"),
	})
	c := runner.ConfigFrom([]string{"GOFLAGS="})
	c.Base = "HEAD"

	got := refactor.OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, root, "calc/calc_test.go", test("n > 10"), judge.State{Result: lang.Green}, nil)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (%s), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
}
