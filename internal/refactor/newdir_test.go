package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A package dir that is not there yet has no tests and no code before the
// edit that adds its first file (#1891): an answer, no problem.
func TestMissingPackageDirHoldsNothing(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})

	if names, problem := before.PackageTests(toy.Toy{}, root, "e2e"); problem != "" || len(names) != 0 {
		t.Errorf("names %v, problem %q; want no names and no problem", names, problem)
	}
	if production, tested, err := packageKinds(toy.Toy{}, root, "e2e"); production || tested || err != nil {
		t.Errorf("production %t, tested %t, error %v; want none of them", production, tested, err)
	}
}

// A package dir that can't be listed for another reason, here as it is a
// file, stays an error: what it holds is unknown.
func TestPackageKindsUnlistable(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc})

	if _, _, err := packageKinds(toy.Toy{}, root, "calc.toy"); err == nil {
		t.Error("a package dir that is a file: want an error")
	}
}
