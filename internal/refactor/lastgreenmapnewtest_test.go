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

// A test a green test edit changed after the map (#1315) has no coverage
// of its version in it, so a removal of code it ran can't be judged on the
// map: todd names the test.
func TestLastGreenMapLacksAChangedTest(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	before := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n\t[ \"$(add 1 1)\" = 2 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	shapes, err := toy.Toy{}.Tests([]byte(before))
	if err != nil {
		t.Fatal(err)
	}
	calc := sha256.Sum256([]byte(toyCalc))
	tests := sha256.Sum256([]byte(before))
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

	if want := "todd has no map of the last green's test_add to judge it against (#1315)"; problem != want {
		t.Errorf("problem = %q, want %q", problem, want)
	}
}
