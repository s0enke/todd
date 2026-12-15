package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A mutation run of a package dir runs only the tests of its own units
// (#1207); a unit whose package the map does not know runs in every dir, as
// before. Toy's argv carries the tests at 5.
func TestRunningUnitsRunsEachDirsOwnTests(t *testing.T) {
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub"}}
	units := []lang.UnitID{{".", "test_a"}, {"sub", "test_b"}, {"new", "test_c"}}
	l := RunningFuncUnits(toy.Toy{}, "", units, cov, time.Second)

	for dir, want := range map[string]string{".": "test_a test_c", "sub": "test_b test_c"} {
		if argv, _ := l.Mutation(dir, nil); argv[5] != want {
			t.Errorf("tests in %s = %q, want %q", dir, argv[5], want)
		}
	}
}
