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

// The tests a mutation run of add in package dir "." gets: those of the
// package that ran its add (test_add, by its top-level name; test_both,
// which also ran other's add), and the test the edit adds (test_new). Not
// the tests that ran only an add of another dir (test_other) or of a test
// file (test_helper), nor those of another package (test_other_pkg). Map
// order varies per call, so it is asked many times: test_both's files come
// in either order.
func TestTestsRunningInPicksTestsThatRanFuncs(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":        add,
		"calc_test.toy":   test,
		"helper_test.toy": add,
		"other/other.toy": add,
	})
	ran := func(pkg, test string, files ...string) lang.Unit {
		u := lang.Unit{Package: pkg, Test: test, Elapsed: time.Second}
		for _, f := range files {
			u.Ran = append(u.Ran, lang.Block{File: f, From: 1, To: 3})
		}
		return u
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{".": ".", "other": "other"},
		Units: []lang.Unit{
			ran(".", "test_add/sum", "calc.toy"),
			ran(".", "test_both", "other/other.toy", "calc.toy"),
			ran(".", "test_other", "other/other.toy"),
			ran(".", "test_helper", "helper_test.toy"),
			ran("other", "test_other_pkg", "calc.toy"),
		},
	}
	edit := test + "test_new() {\n\tadd 1 1\n}\n"

	for range 32 {
		got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc_test.toy", edit, []string{"add"})

		r, ok := got.(running)
		if want := []string{"test_add", "test_both", "test_new"}; !ok || !slices.Equal(r.tests, want) {
			t.Fatalf("got %#v, want a run of only %v", got, want)
		}
	}
}
