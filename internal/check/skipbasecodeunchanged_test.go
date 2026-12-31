package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A test file edited since the skip base by a comment line alone changes
// no test (Q85): its test that passed there and fails now is broken by the
// production edit (#1542). The comment is on disk, as an earlier step left
// it, and the skip base's test differs from HEAD's, so the comparison is
// against the skip base.
func TestSkipBaseJudgesATestOfACodeUnchangedFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n",
	})
	put := func(content string) {
		if err := os.WriteFile(filepath.Join(root, "calc_test.toy"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(test)
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	put("# note\n" + test)

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails)

	want := "test_add passed before the edits to calc.toy, calc_test.toy: if intended, change test_add first so it expects the new behaviour"
	if !ok || v.Cause != "breaks-passing-test" || v.Reason != want {
		t.Errorf("got %+v, %v; want test_add broken", v, ok)
	}
}
