package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// checkTest sets after.ProdAtLastGreen from the saved record's ProdSame, so a
// test edit reaching green from a broken tree whose production is the last
// green's is judged against the last green, not denied test-passes (#1104).
// Without a saved record the production is not known to be the last green's,
// so the flag stays false. Both facts pin the wiring at testedit.go in pass 1.
func TestCheckTestSetsProdAtLastGreen(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n"
	broken := strings.Replace(green, "[ \"$(sub 5 3)\" = 2 ]", "[ \"$(sub 5 3)\" = 9 ]", 1)
	content := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n" // test_sub deleted
	for _, tc := range []struct {
		name   string
		record bool
		cause  string
	}{
		{"a saved green record whose production matches: judged against the last green", true, "test-weakened"},
		{"no record: production is not known to be the last green's", false, "test-passes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
			root := fixture.Committed(t, files)
			if tc.record {
				r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
				if err := base.Save(root, r); err != nil {
					t.Fatal(err)
				}
				if err := Kept.SaveHead(root, covermap.Cache{ // test_add ran add, test_sub ran sub
					Tree: covermap.Tree{Files: r.Files},
					Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
						{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
						{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
					}},
				}); err != nil {
					t.Fatal(err)
				}
			}
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), broken)
			conf := runner.LoadConfig()

			got := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", content)

			if got.Verdict != "deny" || got.Cause != tc.cause {
				t.Errorf("got %s %q (reason %q), want deny %s", got.Verdict, got.Cause, got.Reason, tc.cause)
			}
		})
	}
}
