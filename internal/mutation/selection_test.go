package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// An adapter that can run only some tests picks them per package and
// functions of each mutation run (#497).
func TestTestsSelectingPicksPerPackage(t *testing.T) {
	var picked []string
	l := newSelecting(toy.Toy{}, func(pkg string, funcs []string) lang.Language {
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

	got := newSelecting(l, func(string, []string) lang.Language { return l })

	if dirs := runner.VendorOf(got); !slices.Equal(dirs, []string{"vendor"}) {
		t.Errorf("vendor folders %q, want [vendor]", dirs)
	}
}
