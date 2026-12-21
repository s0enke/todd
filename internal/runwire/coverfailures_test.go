package runwire

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runner/runtest"
)

// A coverage map run logs what its failed units printed (#802).
func TestCoverageRunLogsItsFailures(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_sub() {\n\tfalse\n}\n",
	})
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")

	_, _, _, _ = runner.CoverageRun(git.Adapter{}, failedMapRun{}, c, root, nil, nil, true)

	var got []any
	for _, r := range runtest.Records(t, c.Log) {
		if r["msg"] == "failing test" {
			got = append(got, r["test"])
		}
	}
	if len(got) != 1 || got[0] != "test_sub" {
		t.Errorf("failing tests %v, want test_sub once", got)
	}
}

// failedMapRun is toy whose map runs read as one failed unit.
type failedMapRun struct{ toy.Toy }

func (failedMapRun) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "test_sub", Lines: []string{string(stdout)}}}
}
