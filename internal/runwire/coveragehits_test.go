package runwire

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run that takes a stored pass logs one hit line (#698), that of
// the map's cache: the cache of the check it asks logs none of its own.
func TestCoverageRunLogsOneHitLine(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user cache dir on macOS
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\n",
	})
	var asked [][]string
	l, c := storedEcho{echoUnits{asked: &asked}}, runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	if _, _, _, problem := coverageRun(git.Adapter{}, l, c, root, nil, nil, true); problem != "" {
		t.Fatal(problem)
	}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	_, _, _, problem := coverageRun(git.Adapter{}, l, c, root, nil, []lang.Unit{{Package: ".", Test: "test_add"}}, false)

	lines := slices.DeleteFunc(toytest.Records(t, c.Metrics), func(rec map[string]any) bool { return rec["store"] != "tests" })
	if problem != "" || len(lines) != 1 || lines[0]["msg"] != "store hit" {
		t.Errorf("store lines %v, problem %q; want one hit", lines, problem)
	}
}
