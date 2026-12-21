package runwire

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport/cached"
)

// A test deleted from a file whose other code is unchanged leaves the map
// without a re-run of its package (Q90): with nothing else stale no unit
// runs, with add changed only test_add does.
func TestCoverageMapForgetsGoneTest(t *testing.T) {
	calc := func(add string) string {
		return "add() {\n\techo $((" + add + "))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	}
	tests := func(names ...string) string {
		src := ". ./calc.toy\n"
		for _, name := range names {
			src += name + "() {\n\t:\n}\n"
		}
		return src
	}
	for _, tc := range []struct {
		name, add string
		asked     []string
	}{
		{"nothing else stale", "$1 + $2", []string{"all"}},
		{"Add changed", "$2 + $1", []string{"all", "test_add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      calc("$1 + $2"),
				"calc_test.toy": tests("test_add", "test_sub"),
			})
			var asked []string
			l, c := mapRun{asked: &asked}, runner.LoadConfig()
			if _, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, nil); problem != "" {
				t.Fatal(problem)
			}

			m, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, map[string]string{"calc.toy": calc(tc.add), "calc_test.toy": tests("test_add")})

			saved, _ := cached.Load(root)
			for _, got := range []lang.CoverageMap{m, saved.Map} {
				if problem != "" || len(got.Units) != 1 || got.Units[0].Test != "test_add" || !slices.Equal(asked, tc.asked) {
					t.Errorf("map %v, problem %q, asked %v; want test_add alone, asked %v", got.Units, problem, asked, tc.asked)
				}
			}
		})
	}
}

// mapRun is toy whose coverage map run prints a canned map instead of
// running a toolchain: test_add's and test_sub's units when asked for
// every unit, else test_add's alone. It records what each run was asked for.
type mapRun struct {
	toy.Toy
	asked *[]string
}

func (k mapRun) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	units := "ran calc.toy 2\npass test_add\n"
	if only == nil {
		*k.asked = append(*k.asked, "all")
		units += "ran calc.toy 5\npass test_sub\n"
	}
	for _, u := range only {
		*k.asked = append(*k.asked, u.Test)
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", units}}
}
