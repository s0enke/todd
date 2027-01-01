package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The metrics line of a check that stopped at red joins to the verdict of
// the same check by check_id (#2362).
func TestCheckStoppedAtRedJoinsToItsVerdict(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests})
	conf := runner.LoadConfig()
	base.EnsureMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ForEdit(git.Adapter{}, conf, toy.Toy{}, root), root)
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", tests+"test_more() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n")

	ids := map[any][]any{}
	for _, r := range toytest.Records(t, conf.Metrics) {
		ids[r["msg"]] = append(ids[r["msg"]], r["check_id"])
	}
	stopped, ended := ids["stopped at red"], ids["check"]
	if v.Cause != "red" || len(stopped) != 1 || len(ended) != 1 || stopped[0] == nil || stopped[0] != ended[0] {
		t.Errorf("verdict %+v, check ids %v of \"stopped at red\" and %v of \"check\"; want red and the same id once in each", v, stopped, ended)
	}
}
