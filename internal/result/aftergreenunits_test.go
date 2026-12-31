package result

import (
	"maps"
	"os"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit on a green tree gives the result of each unit of its
// coverage run (#1000): a deny names the tests that failed, and a removal
// knows which tests it broke.
func TestAfterGreenUnits(t *testing.T) {
	root, log := toyProject(t)
	if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: "fail test_add\npass test_other\n", units: "fail test_add\n", log: log}, config(), root, map[string]string{"calc.toy": toySub})

	if want := map[lang.UnitID]bool{{".", "test_add"}: false, {".", "test_other"}: true}; problem != "" || s.Result != lang.Red || !maps.Equal(s.Units, want) {
		t.Errorf("got %v %v %q, want red with units %v", s.Result, s.Units, problem, want)
	}
}
