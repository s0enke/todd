package mutation

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A test the coverage map has not timed leaves the adapter's whole mutation
// run: there is no limit to give a run of only the tests (#396).
func TestTestsRunningInUntimed(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add})
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}},
	}

	got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc.toy", strings.Replace(add, "+", "-", 1), []string{"add"})

	if _, ok := got.(toy.Toy); !ok {
		t.Errorf("got %T, want the adapter itself", got)
	}
}

// An adapter that can run only some tests picks them per package and
// functions of each mutation run (#497).
func TestTestsSelectingPicksPerPackage(t *testing.T) {
	var picked []string
	l := Selecting(toy.Toy{}, func(pkg string, funcs []string) lang.Language {
		picked = append([]string{pkg}, funcs...)
		return toy.Toy{}
	})

	l.Mutation("calc", []string{"add"})

	if !slices.Equal(picked, []string{"calc", "add"}) {
		t.Errorf("picked %q, want [calc add]", picked)
	}
}

// An adapter that cannot run only some tests stays itself (#497): a wrapper
// would hide its other abilities, as the vendor folder PHP's mutation run
// needs in the shadow copy.
func TestTestsSelectingLeavesOtherAdaptersAlone(t *testing.T) {
	l := fixture.Vendoring{}

	got := Selecting(l, func(string, []string) lang.Language { return l })

	if dirs := runner.VendorOf(got); !slices.Equal(dirs, []string{"vendor"}) {
		t.Errorf("vendor folders %q, want [vendor]", dirs)
	}
}
