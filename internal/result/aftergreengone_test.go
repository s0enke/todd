package result

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// When the affected tests are all gone, AfterGreen runs every test plainly
// (#277) and names the ones that failed in s.Units (#1000): a deny names the
// failing tests, and a removal is judged by which units failed. Here the
// affected test ran only in another package, so the full plain run settles
// it, and a test it fails is named.
func TestAfterGreenGoneNamesFailedTests(t *testing.T) {
	root, log := toyProject(t)
	if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	l := toyCanned{dirty: toyNone, all: "fail test_broken\n", cov: "pass test_add other\n", log: log}
	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

	key := lang.UnitID{".", "test_broken"}
	if v, ok := s.Units[key]; problem != "" || s.Result != lang.Red || !ok || v {
		t.Errorf("got %v %q, s.Units[%v]=(%v,%v); want red naming the failed test", s.Result, problem, key, v, ok)
	}
}
