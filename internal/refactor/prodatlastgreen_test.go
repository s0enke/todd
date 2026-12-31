package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit that reaches green from a red tree while no production changed
// since the last green is judged against that last green, not the broken tree
// before it, which detects nothing (#1104): a mutant only the deleted test
// caught at the last green is lost, one it never caught is not. Without the
// fact the red tree would deny it test-passes.
func TestOfWithProdAtLastGreen(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	broken := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", "[ \"$(sub 3 2)\" = 9 ]", 1)
	for _, tc := range []struct {
		name   string
		subRan lang.Block
		after  judge.State
		cause  string
	}{
		{"the deleted test caught nothing at the last green", lang.Block{File: "calc.toy", From: 3, To: 3},
			judge.State{Result: lang.Green, ProdAtLastGreen: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}, "refactor"},
		{"the deleted test alone caught a mutant", lang.Block{File: "calc.toy", From: 6, To: 6},
			judge.State{Result: lang.Green, ProdAtLastGreen: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}, "test-weakened"},
		{"production is not the last green's", lang.Block{File: "calc.toy", From: 6, To: 6},
			judge.State{Result: lang.Green}, "test-passes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{
				Tree: covermap.Tree{Files: record.Files},
				Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
					{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
					{Package: ".", Test: "test_sub", Ran: []lang.Block{tc.subRan}},
				}},
			}); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), broken) // a red tree before the edit

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", content, tc.after, nil)

			if got.Cause != tc.cause {
				t.Errorf("got %+v, want cause %s", got, tc.cause)
			}
		})
	}
}
