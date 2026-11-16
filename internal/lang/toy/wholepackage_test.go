package toy

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A unit with no test name is its whole package (lang.Unit), toy's only
// one: a run of it runs every test, as Go's runs do, also beside named
// units.
func TestWholePackageUnitRunsEveryTest(t *testing.T) {
	whole := []lang.Unit{{Package: ".", Test: "test_add"}, {Package: "."}}

	if got := (Toy{}).Units(0, whole).Argv; !slices.Equal(got, (Toy{}).Units(0, nil).Argv) {
		t.Errorf("Units: got the tests %q, want every test (none named)", got[min(4, len(got)):])
	}
	if got := (Toy{}).UnitsCommand(func([]lang.Unit) time.Duration { return 0 }, whole); !slices.Equal(got, []string{"bash", "-c", run, "bash"}) {
		t.Errorf("UnitsCommand: got the tests %q, want every test (none named)", got[min(4, len(got)):])
	}
}
