package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A kept test that ran only the guard a removal deleted runs base after
// the removal's end (#1384): the end runs it again, and the last green's
// map lists base's line for it.
func TestRemovalEndRunsTheKeptTestsAgain(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{
		"fee.toy":      "fee() {\n\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n",
		"fee_test.toy": ". ./fee.toy\ntest_fee() {\n\t[ -n \"$(fee 200)\" ]\n}\ntest_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n",
	}
	root := fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	c := runner.LoadConfig()
	removed := "fee() {\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n"
	if v := Check(git.Adapter{}, toy.Toy{}, c, root, "fee.toy", removed); v.Verdict != "allow" || v.Cause != "removal" {
		t.Fatalf("deletion: got %+v, want allow removal", v)
	}
	if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(removed), 0o644); err != nil {
		t.Fatal(err)
	}

	v := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, c, root, "fee_test.toy", ". ./fee.toy\ntest_fee() {\n\t[ -n \"$(fee 200)\" ]\n}\n")

	m, _ := base.Map(Kept, root)
	i := slices.IndexFunc(m.Map.Units, func(u lang.Unit) bool { return u.Test == "test_fee" })
	if v.Verdict != "allow" || i < 0 || !slices.Contains(m.Map.Units[i].Ran, lang.Block{File: "fee.toy", From: 5, To: 5}) {
		t.Errorf("got %+v, map %+v; want an allow, test_fee running fee.toy:5", v, m.Map.Units)
	}
}
