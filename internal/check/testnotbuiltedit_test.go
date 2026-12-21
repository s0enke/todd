package check

import (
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

// noTestBuilt is toy whose listing says no test build compiles any test
// file.
type noTestBuilt struct{ toy.Toy }

func (noTestBuilt) BuiltTestFiles([]byte) (map[string]bool, error) { return map[string]bool{}, nil }

// A new test file no test build compiles runs no test (#1410): allowed as
// test-not-built, and the last green stays where it was.
func TestEditToUnbuiltTestFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	l := noTestBuilt{}

	v := checkEdit(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, l, runner.ForEdit(runner.LoadConfig(), l, root), root, "e2e_test.toy", ". ./calc.toy\ntest_e2e() {\n\tfalse\n}\n")

	if v.Verdict != "allow" || v.Cause != "test-not-built" {
		t.Errorf("got %+v, want allow test-not-built", v)
	}
	if rec, _ := base.Load(root); rec.Files["e2e_test.toy"] != "" {
		t.Errorf("last green has e2e_test.toy at %s; want it unmoved", rec.Files["e2e_test.toy"])
	}
}
