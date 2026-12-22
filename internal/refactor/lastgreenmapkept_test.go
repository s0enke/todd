package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The last green's map moves through a production file's deletion
// (#1026): a deleted line's block is gone from the map, a kept line's
// block stays (#1554).
func TestLastGreenMapDropsADeletedLine(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	calc := sha256.Sum256([]byte(toyCalc))
	tests := sha256.Sum256([]byte(toyTests))
	head := covcache.Cache{
		Tree: covcache.Tree{Files: map[string]string{"calc.toy": hex.EncodeToString(calc[:]), "calc_test.toy": hex.EncodeToString(tests[:])}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
		}},
	}
	if err := covcache.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
	since := base.Of(git.Adapter{}, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# calc\nadd() {\n"+toyAddLine+"\n}\nsub() {\n}\n")

	cov, problem := LastGreenMap(git.Adapter{}, toy.Toy{}, root, since)

	if problem != "" || len(cov.Units) != 2 || !slices.Equal(cov.Units[0].Ran, []lang.Block{{File: "calc.toy", From: 3, To: 3}}) || len(cov.Units[1].Ran) != 0 {
		t.Errorf("map %+v, problem %q; want test_add with calc.toy:3, test_sub with no block", cov.Units, problem)
	}
}
