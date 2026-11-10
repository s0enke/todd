package check

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// vendoring is an adapter with a vendor folder that cannot run only some
// tests, as PHP's.
type vendoring struct{ lang.Language }

func (vendoring) Vendor() (dir, lock string) { return "vendor", "composer.lock" }

// An adapter that cannot run only some tests stays itself (#497): a wrapper
// would hide its other abilities, as the vendor folder PHP's mutation run
// needs in the shadow copy.
func TestTestsSelectingLeavesOtherAdaptersAlone(t *testing.T) {
	l := vendoring{}

	got := testsSelecting(l, func(string, []string) lang.Language { return l })

	if dirs := runner.VendorOf(got); !slices.Equal(dirs, []string{"vendor"}) {
		t.Errorf("vendor folders %q, want [vendor]", dirs)
	}
}

// An adapter that can run only some tests picks them per package and
// functions of each mutation run (#497).
func TestTestsSelectingPicksPerPackage(t *testing.T) {
	var picked []string
	l := testsSelecting(golang.Go{}, func(pkg string, funcs []string) lang.Language {
		picked = append([]string{pkg}, funcs...)
		return golang.Go{}
	})

	l.Mutation("calc", []string{"Add"})

	if !slices.Equal(picked, []string{"calc", "Add"}) {
		t.Errorf("picked %q, want [calc Add]", picked)
	}
}
