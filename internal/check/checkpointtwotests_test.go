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

// A test-only checkpoint judges each changed test file on a base that
// holds the ones judged before it (#1038): b_test.toy calls five, a helper
// the change adds to a_test.toy. Judged on the base as committed, five
// would be missing and the toy package would not build.
func TestTestOnlyCheckpointJudgesOnTheEarlierFiles(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":   "add() {\n\techo $(($1 + $2))\n}\n",
		"a_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"b_test.toy": ". ./calc.toy\ntest_add_again() {\n\t[ \"$(add 3 2)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), ". ./calc.toy\nfive() {\n\techo 5\n}\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), ". ./a_test.toy\ntest_add_again() {\n\t[ \"$(add 3 2)\" = \"$(five)\" ]\n}\n")

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want an allow", got)
	}
}
