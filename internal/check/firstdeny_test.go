package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A checkpoint of a change to tests only is denied at the first changed
// test file the check denies (Q75): here add_test.toy, weakened, though
// sub_test.toy after it is a refactor.
func TestCheckTreeDeniesAtFirstDeniedTestFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(name, call, want string) string {
		return ". ./calc.toy\n" + name + "() {\n\t[ \"$(" + call + ")\" = " + want + " ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":     "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"add_test.toy": test("test_add", "add 2 3", "5"),
		"sub_test.toy": test("test_sub", "sub 3 2", "1"),
	})
	fixture.WriteFile(t, filepath.Join(root, "add_test.toy"), ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "sub_test.toy"), test("test_sub", "sub 5 4", "1"))

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
