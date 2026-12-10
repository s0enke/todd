package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A dir with no unit of its own runs every unit's test, as before #1207:
// with none, toy and PHP would run all the dir's tests, failing ones too.
func TestRunningUnitsWithNoneOfTheDirsOwnRunsAll(t *testing.T) {
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub"}}
	l := RunningUnits(toy.Toy{}, []lang.UnitID{{"sub", "test_b"}}, cov, time.Second)

	if argv, _ := l.Mutation(".", nil); argv[5] != "test_b" {
		t.Errorf("tests in . = %q, want test_b", argv[5])
	}
}
