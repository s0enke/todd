package mutation

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A test the coverage map has not timed leaves the adapter's whole mutation
// run: there is no limit to give a run of only the tests (#396).
func TestTestsRunningInUntimed(t *testing.T) {
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": add})
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": "."},
		Units:    []lang.Unit{{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}},
	}

	got := TestsRunningIn(golang.Go{}, runner.Config{}, cov, root, ".", "calc.go", strings.Replace(add, "+", "-", 1), []string{"Add"})

	if _, ok := got.(golang.Go); !ok {
		t.Errorf("got %T, want the adapter itself", got)
	}
}

// An adapter that can run only some tests picks them per package and
// functions of each mutation run (#497).
func TestTestsSelectingPicksPerPackage(t *testing.T) {
	var picked []string
	l := Selecting(golang.Go{}, func(pkg string, funcs []string) lang.Language {
		picked = append([]string{pkg}, funcs...)
		return golang.Go{}
	})

	l.Mutation("calc", []string{"Add"})

	if !slices.Equal(picked, []string{"calc", "Add"}) {
		t.Errorf("picked %q, want [calc Add]", picked)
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
