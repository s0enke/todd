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

// With every test file as in HEAD, git has no test to put back: the
// test-passes deny names no way back to the last commit (#1575).
func TestTestPassesAtHeadNamesNoWayBack(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc + "sub() {\n\techo $(($1 - $2))\n}\n", "calc_test.toy": strings.Replace(green, "= 5", "= 9", 1)})
	r, _ := base.Next(toy.Toy{}, base.Record{}, map[string]string{"calc.toy": calc, "calc_test.toy": green}, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", green+"test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")

	if got.Cause != "test-passes" || strings.Contains(got.Reason, "git checkout HEAD") {
		t.Errorf("got %s %q (reason %q), want test-passes without a way back to HEAD", got.Verdict, got.Cause, got.Reason)
	}
}
