package check

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// An allowed green test edit moves the last green to the tree with it
// while no production file changed since (Q86, #559): one that adds a
// test, and one that rewords a test as a refactor.
func TestGreenTestEditMovesTheRecord(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, tc := range []struct{ name, edit string }{
		{"adds a test", tests + "test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"},
		{"rewords a test", ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" -eq 5 ]\n}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": calc, "calc_test.toy": tests}
			root := fixture.Committed(t, files)
			r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}

			v := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", tc.edit)

			got, _ := base.Load(root)
			sum := sha256.Sum256([]byte(tc.edit))
			if v.Verdict != "allow" || got.Files["calc_test.toy"] != hex.EncodeToString(sum[:]) {
				t.Errorf("got %+v, record of calc_test.toy %s; want an allow and the edit's hash", v, got.Files["calc_test.toy"])
			}
		})
	}
}
