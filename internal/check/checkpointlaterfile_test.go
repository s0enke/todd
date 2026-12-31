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

// A test-only checkpoint judges every changed test file, the later ones on
// a copy of the base that holds the earlier (#562): add_test.toy is
// reworded and passes, sub_test.toy, judged after it, weakens its check.
func TestTestOnlyCheckpointJudgesTheLaterFiles(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":     "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"add_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"sub_test.toy": ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "add_test.toy"), ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" -eq 5 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "sub_test.toy"), ". ./calc.toy\ntest_sub() {\n\tsub 3 2 >/dev/null\n}\n")

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "HEAD")

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
