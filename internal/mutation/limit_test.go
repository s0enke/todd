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

// A run of only the tests that ran funcs stops each mutant after pass
// two's limit for every test the package's run can run (Q82, #497):
// test_sub's time counts though only test_add ran add, another package's
// test_other's does not.
func TestTestsRunningInLimitsByTheRunnableTests(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	ran := func(pkg, test string, elapsed time.Duration, from, to int) lang.Unit {
		return lang.Unit{Package: pkg, Test: test, Elapsed: elapsed, Ran: []lang.Block{{File: "calc.toy", From: from, To: to}}}
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{".": ".", "other": "other"},
		Units: []lang.Unit{
			ran(".", "test_add", time.Second, 1, 3),
			ran(".", "test_sub", 3*time.Second, 4, 6),
			ran("other", "test_other", time.Minute, 1, 3),
		},
	}

	got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc.toy", prod, []string{"add"})

	r, ok := got.(running)
	if want := runner.Limit(4 * time.Second); !ok || r.limit != want || !slices.Equal(r.tests, []string{"test_add"}) {
		t.Errorf("got %#v, want a run of only test_add stopped after %s", got, want)
	}
}
