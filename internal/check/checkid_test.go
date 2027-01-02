package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The lines that one check writes to the metrics file have the same check_id:
// a reader joins them by it (#891, #1591, #2362). The events carry no
// check_id, so this test reads real lines. It is also the wiring test of the
// path from a check in process to the metrics file (#1888).
func TestLinesOfACheckShareItsCheckID(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests})
	l := fingerprinted{} // with an outcome store: the check looks up in it
	conf := runner.LoadConfig()
	conf.Cache = filepath.Join(t.TempDir(), "outcomes")
	base.EnsureMap(runwire.Kept, git.Adapter{}, l, runner.ForEdit(git.Adapter{}, conf, l, root), root)
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, conf, root, "calc_test.toy", tests+"test_more() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n")

	ids := map[any][]any{}
	for _, r := range toytest.Records(t, conf.Metrics) {
		ids[r["msg"]] = append(ids[r["msg"]], r["check_id"])
	}
	ended := ids["check"]
	if v.Cause != "red" || len(ended) != 1 || ended[0] == nil || ended[0] == "" {
		t.Fatalf("verdict %+v, check ids %v of \"check\"; want red and one id", v, ended)
	}
	for _, msg := range []string{"check start", "store lookups", "stopped at red"} {
		if got := ids[msg]; len(got) != 1 || got[0] != ended[0] {
			t.Errorf("check ids %v of %q, want %v once", got, msg, ended[0])
		}
	}
}
