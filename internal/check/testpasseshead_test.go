package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test-passes deny on a tree that is not green names a way out (#1575,
// ADR 0012): the test files git can put back to HEAD, and that a Write of a
// file's content in HEAD is allowed.
func TestTestPassesNamesTheWayBackToHead(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), calc+"sub() {\n\techo $(($1 - $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(green, "= 5", "= 9", 1))
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", green+"test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")

	want := ". Or go back to the last commit: git checkout HEAD -- calc_test.toy; a Write of a file's content in HEAD is allowed (#1575)"
	if got.Cause != "test-passes" || !strings.HasPrefix(got.Reason, "test passes without new code") || !strings.HasSuffix(got.Reason, want) {
		t.Errorf("got %s %q (reason %q), want test-passes ending %q", got.Verdict, got.Cause, got.Reason, want)
	}
}
