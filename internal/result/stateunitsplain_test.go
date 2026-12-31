package result

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// Without affected, a production edit whose dirty tests pass runs every
// test: each unit that run saw says whether it passed, beside the dirty
// run's.
func TestStateUnitsPlainRun(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache on macOS
	root, log := toyProject(t)
	other := strings.ReplaceAll(toyGreen, "test_add", "test_zero")
	l := toyCanned{dirty: toyGreen, all: other, log: log}

	s, _ := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap}, false)

	want := map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_zero"}: true}
	if len(s.Units) != len(want) || !s.Units[lang.UnitID{".", "test_add"}] || !s.Units[lang.UnitID{".", "test_zero"}] {
		t.Errorf("units %v, want %v", s.Units, want)
	}
}
