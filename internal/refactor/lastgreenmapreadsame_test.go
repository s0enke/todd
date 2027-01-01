package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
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

// A test the removal's judgement reads may sit in a test file of another
// version than the map's, as long as the test itself has the map's shape
// (#1315, #1382): the map moves through calc.toy's deletion.
func TestLastGreenMapReadsAnUnchangedTestOfAnotherFileVersion(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	shapes, err := toy.Toy{}.Tests([]byte(toyTests))
	if err != nil {
		t.Fatal(err)
	}
	calc := sha256.Sum256([]byte(toyCalc))
	tests := sha256.Sum256([]byte("# before the test edit\n" + toyTests))
	head := covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.toy": hex.EncodeToString(calc[:]), "calc_test.toy": hex.EncodeToString(tests[:])},
			Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: shapes}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
		}},
	}
	if err := runwire.Kept.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
	since := base.Of(git.Adapter{}, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# calc\nadd() {\n"+toyAddLine+"\n}\nsub() {\n}\n")

	_, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, since)

	if problem != "" {
		t.Errorf("problem = %q, want none: test_add and test_sub have the map's shape", problem)
	}
}
