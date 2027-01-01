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

// Before the first last green the map is HEAD's and the base T0 (#560): a
// production file the map ran that changed between them is of another
// version, though it did not change since T0.
func TestLastGreenMapOfAnotherVersionThanT0(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	sum := sha256.Sum256([]byte(toyCalc))
	head := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.toy": hex.EncodeToString(sum[:])}},
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}}}},
	}
	if err := runwire.Kept.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# moved\n"+toyCalc)

	_, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, base.Of(git.Adapter{}, toy.Toy{}, root))

	if want := "the last green's map is of another version of calc.toy"; problem != want {
		t.Errorf("problem = %q, want %q", problem, want)
	}
}
