package runner

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// A coverage run stores each passing test's result for its tree like a
// units run (Q98, #594): a units run of those tests on the same tree in the
// next check runs only the failed one, which may have panicked: a units run
// tells that apart.
func TestCoverageRunStoresItsResults(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\tfalse\n}\n",
	})
	k := toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	if _, _, _, problem := coverageRun(git.Adapter{}, k, c, root, nil, nil, true); problem != "" {
		t.Fatal(problem)
	}
	c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check

	r, _, results, problem := UnitsRunBy(git.Adapter{}, k, c, root, nil, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_sub"}})

	if asked := toytest.AskedLines(t, k.Asked); problem != "" || !slices.Equal(asked, []string{"test_sub"}) || r != lang.Green || len(results) != 2 {
		t.Errorf("asked %q, result %v, results %v, problem %q; want test_sub asked, green", asked, r, results, problem)
	}
}

// brokenUnits is askedUnits whose broken_ test does not build, as toy
// reports it: the run is amber.
type brokenUnits struct{ toytest.AskedUnits }

func (k brokenUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "$*" >> "$log"; for t; do case $t in broken_*) echo "build-failed $t";; *) echo "pass $t";; esac; done`, "sh", k.Asked}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// An amber run (a build failure, a panic) stores no test's result (Q88):
// its failures are no test's own, so the next run runs them all again.
func TestAmberRunStoresNothing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := brokenUnits{toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}}
	c := LoadConfig()
	c.Cache = t.TempDir()
	units := []lang.Unit{{Package: ".", Test: "a"}, {Package: ".", Test: "broken_b"}}
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	if _, _, _, problem := UnitsRunBy(git.Adapter{}, k, c, root, nil, units); problem != "" {
		t.Fatal(problem)
	}
	c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check

	r, cause, _, problem := UnitsRunBy(git.Adapter{}, k, c, root, nil, units)

	if asked := toytest.AskedLines(t, k.Asked); problem != "" || !slices.Equal(asked, []string{"a broken_b", "a broken_b"}) || r != lang.Amber || cause != "compile-error" {
		t.Errorf("asked %q, result %v %q, problem %q; want both runs asked for both, amber compile-error", asked, r, cause, problem)
	}
}
