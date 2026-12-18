package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// passingAtTree is a last green's tree with keep_test.toy's tests body.
func passingAtTree(t *testing.T, body string) string {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	return fixture.Committed(t, map[string]string{
		"keep.toy":      "keep() {\n\techo kept\n}\n",
		"keep_test.toy": ". ./keep.toy\n" + body,
	})
}

// A mutant whose units all fail plainly leaves moved and from; one with
// a unit that passes plainly stays (#1505).
func TestPassingAtDropsFailing(t *testing.T) {
	tree := passingAtTree(t, "test_bad() {\n\tfalse\n}\ntest_good() {\n\t[ \"$(keep)\" = kept ]\n}\n")
	bad, good := lang.Unit{Package: ".", Test: "test_bad", Failed: true}, lang.Unit{Package: ".", Test: "test_good", Failed: true}
	m1, m2 := lang.Mutant{ID: "m1"}, lang.Mutant{ID: "m2"}
	units := map[lang.Mutant][]lang.Unit{m1: {bad}, m2: {bad, good}}

	moved, from, problem := passingAt(toy.Toy{}, headConfig(), tree, []lang.Mutant{m1, m2}, []lang.Mutant{{ID: "f1"}, {ID: "f2"}}, units)

	if problem != "" || len(moved) != 1 || moved[0] != m2 || len(from) != 1 || from[0].ID != "f2" || len(units[m2]) != 1 || units[m2][0].Test != "test_good" {
		t.Errorf("moved %v, from %v, units %v, problem %q; want m2 from f2 with test_good alone", moved, from, units, problem)
	}
}

// Only a unit that failed while mapped runs plainly: test_a passed under
// coverage and fails plainly, and still stays.
func TestPassingAtRunsOnlyFailed(t *testing.T) {
	tree := passingAtTree(t, "test_a() {\n\t[ -n \"$toy_trace\" ]\n}\n")
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}

	moved, _, problem := passingAt(toy.Toy{}, headConfig(), tree, []lang.Mutant{m}, []lang.Mutant{m}, units)

	if problem != "" || len(moved) != 1 || len(units[m]) != 1 {
		t.Errorf("moved %v, units %v, problem %q; want m with test_a", moved, units, problem)
	}
}

// An error from the plain run is the caller's problem.
func TestPassingAtProblem(t *testing.T) {
	tree := passingAtTree(t, "test_a() {\n\t:\n}\n")
	c := headConfig()
	c.Until = time.Now().Add(-time.Second)
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a", Failed: true}}}

	if _, _, problem := passingAt(toy.Toy{}, c, tree, []lang.Mutant{m}, []lang.Mutant{m}, units); problem == "" {
		t.Error("no problem; want the run's")
	}
}
