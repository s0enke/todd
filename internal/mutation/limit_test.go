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

// A run of only the tests that ran funcs stops each mutant after the limit
// of those selected tests, not the whole package (Q82, #1066): only test_add
// ran add, so its 1 s sets the limit; test_sub's 3 s does not count, it never
// runs the mutant, and another package's test_other does not either.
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
	if want := runner.Limit(time.Second); !ok || r.limit != want || !slices.Equal(r.tests, []string{"test_add"}) {
		t.Errorf("got %#v, want a run of only test_add stopped after %s", got, want)
	}
}

// A test the edit adds is selected but has no time in the map yet, so the
// limit cannot be summed from only the selected tests. todd then widens the
// limit to the whole package's, not the shorter one of the timed selected
// tests, so a slow new test does not time out every mutant into a false kill
// (Q77, #1066). Here test_new (added, untimed) is selected next to test_add
// (1 s); test_sub (3 s) ran sub, not add, so it is not selected — but once a
// selected test is untimed the limit follows the whole package (4 s), not
// test_add's 1 s alone.
func TestTestsRunningInWidensTheLimitForAnUntimedAddedTest(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	test := ". ./calc.toy\ntest_add() {\n\tadd 1 2\n}\ntest_sub() {\n\tsub 3 1\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod, "calc_test.toy": test})
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units: []lang.Unit{
			{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
			{Package: ".", Test: "test_sub", Elapsed: 3 * time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
		},
	}
	edit := test + "test_new() {\n\tadd 1 1\n}\n"

	got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc_test.toy", edit, []string{"add"})

	r, ok := got.(running)
	if want := runner.Limit(4 * time.Second); !ok || r.limit != want {
		t.Errorf("got %#v, want the mutant limited to the whole package's %s, not test_add's alone", got, want)
	}
}
