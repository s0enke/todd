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

// unreadOther is a second package's production file and test, which the
// map ran apart from calc.toy; the test changed by a green test edit since
// the map.
const (
	unreadOther      = "mul() {\n\techo $(($1 * $2))\n}\n"
	unreadOtherTests = ". ./other.toy\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n"
)

// unreadHead saves a map of calc.toy, its tests and other.toy, where
// test_mul's test file was of another version at the map.
func unreadHead(t *testing.T, root string) {
	t.Helper()
	before := ". ./other.toy\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n\t[ \"$(mul 1 1)\" = 1 ]\n}\n"
	calcShapes, err := toy.Toy{}.Tests([]byte(toyTests))
	if err != nil {
		t.Fatal(err)
	}
	otherShapes, err := toy.Toy{}.Tests([]byte(before))
	if err != nil {
		t.Fatal(err)
	}
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	head := covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.toy": hash(toyCalc), "calc_test.toy": hash(toyTests), "other.toy": hash(unreadOther), "other_test.toy": hash(before)},
			Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: calcShapes}, "other_test.toy": {Tests: otherShapes}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
			{Package: ".", Test: "test_mul", Ran: []lang.Block{{File: "other.toy", From: 2, To: 2}}},
		}},
	}
	if err := runwire.Kept.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
}

// A removal is judged on the map units of the tests that ran a production
// file changed since the last green (#1382): test_mul, refactored green
// since the map, ran only other.toy, so its map's version is not read and
// the map moves through calc.toy's deletion.
func TestLastGreenMapOfAnUnreadChangedTestInARemoval(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "other.toy": unreadOther, "other_test.toy": unreadOtherTests})
	unreadHead(t, root)
	since := base.Of(git.Adapter{}, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# calc\nadd() {\n"+toyAddLine+"\n}\nsub() {\n}\n")

	_, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, since)

	if problem != "" {
		t.Errorf("problem = %q, want none: test_mul ran no file the removal changed", problem)
	}
}

// A test edit while production is the last green's (Q116) reads no map
// unit of a production change (#1382): test_mul, refactored green since
// the map, is not read.
func TestLastGreenMapOfAnUnreadChangedTestWithNoProductionChange(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "other.toy": unreadOther, "other_test.toy": unreadOtherTests})
	unreadHead(t, root)

	_, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, base.Of(git.Adapter{}, toy.Toy{}, root))

	if problem != "" {
		t.Errorf("problem = %q, want none: no production file changed since the last green", problem)
	}
}
