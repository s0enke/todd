package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// A file marked Removed is not in the shadow copy (#1224).
func TestShadowWithRemoved(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "wrong_test.toy": "test_wrong() {\n\tfalse\n}\n"})

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"wrong_test.toy": Removed})
	defer func() { _ = os.RemoveAll(shadow) }()

	if _, err := os.Lstat(filepath.Join(shadow, "wrong_test.toy")); problem != "" || !os.IsNotExist(err) {
		t.Errorf("problem %q, wrong_test.toy: %v; want it removed", problem, err)
	}
}

// A run with a test file marked Removed runs without that file and its
// tests (#1224).
func TestUnitsResultRemoved(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":       "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":  "test_gone() {\n\t[ ! -e wrong_test.toy ]\n}\n",
		"wrong_test.toy": "test_wrong() {\n\tfalse\n}\n",
	})
	c := LoadConfig()
	c.TestTimeout = time.Minute

	r, results, problem := UnitsResult(toddignore.VCS, toy.Toy{}, c, root, map[string]string{"wrong_test.toy": Removed}, nil)

	if _, ran := results[lang.UnitID{".", "test_wrong"}]; r != lang.Green || ran || !results[lang.UnitID{".", "test_gone"}] || problem != "" {
		t.Errorf("got %v, units %v, problem %q; want green, test_gone passed, no test_wrong", r, results, problem)
	}
}
