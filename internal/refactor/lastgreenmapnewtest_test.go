package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A test a green test edit added after the map (#1315) has no coverage in
// it, so a removal can't be judged on the map: todd names the test.
func TestLastGreenMapLacksANewTest(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	before := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	shapes, err := toy.Toy{}.Tests([]byte(before))
	if err != nil {
		t.Fatal(err)
	}
	calc := sha256.Sum256([]byte(toyCalc))
	tests := sha256.Sum256([]byte(before))
	head := covcache.Cache{
		Tree: covcache.Tree{
			Files: map[string]string{"calc.toy": hex.EncodeToString(calc[:]), "calc_test.toy": hex.EncodeToString(tests[:])},
			Tests: map[string]covcache.TestFile{"calc_test.toy": {Tests: shapes}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{
			{File: "calc.toy", From: 3, To: 3},
			{File: "calc_test.toy", From: 2, To: 3},
		}}}},
	}
	if err := covcache.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}

	_, problem := lastGreenMap(toy.Toy{}, root, base.Of(toy.Toy{}, root))

	if want := "todd has no map of the last green's test_sub to judge it against (#1315)"; problem != want {
		t.Errorf("problem = %q, want %q", problem, want)
	}
}
