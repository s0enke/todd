package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A green test edit moves the record and not the map (#1315), so a test
// file the map ran may be of another version than the record's; the map
// still moves through the removal.
func TestLastGreenMapOfAnotherTestFileVersion(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	calc := sha256.Sum256([]byte(toyCalc))
	tests := sha256.Sum256([]byte("# before the test edit\n" + toyTests))
	shapes, err := toy.Toy{}.Tests([]byte(toyTests))
	if err != nil {
		t.Fatal(err)
	}
	head := covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.toy": hex.EncodeToString(calc[:]), "calc_test.toy": hex.EncodeToString(tests[:])},
			Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: shapes}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{
			{File: "calc.toy", From: 3, To: 3},
			{File: "calc_test.toy", From: 1, To: 1},
		}}}},
	}
	if err := runwire.Kept.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}

	_, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, base.Of(git.Adapter{}, toy.Toy{}, root))

	if problem != "" {
		t.Errorf("problem = %q, want none: only production files must match the record", problem)
	}
}
