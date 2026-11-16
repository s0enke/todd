package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit that shifts lines (#620): the map is of the tree after
// the edit, the file on disk still the one before it. The tests that ran
// the edit's functions (mul, sub) are named by the edited file's new
// content, so test_sub is picked for sub's new lines, not test_neg.
func TestTestsRunningInNamesFuncsOfTheEditedFile(t *testing.T) {
	before := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nneg() {\n\techo $((-$1))\n}\n"
	after := "add() {\n\techo $(($1 + $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\nsub() {\n\techo $(($1 + -$2))\n}\nneg() {\n\techo $((-$1))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy": before,
	})
	ran := func(test string, from, to int) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: from, To: to}}}
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units:    []lang.Unit{ran("test_add", 1, 3), ran("test_mul", 4, 6), ran("test_sub", 7, 9), ran("test_neg", 10, 12)},
	}

	got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc.toy", after, []string{"mul", "sub"})

	r, ok := got.(running)
	if want := []string{"test_mul", "test_sub"}; !ok || !slices.Equal(r.tests, want) {
		t.Errorf("got %#v, want a run of only %v", got, want)
	}
}
