package runwire

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run that takes a stored pass emits one hit (#698), that of
// the map's cache: the cache of the check it asks emits none of its own.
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
	var heard domaineventtest.Memory
	c.Events = &heard

	_, _, _, problem := coverageRun(git.Adapter{}, l, c, root, nil, []lang.Unit{{Package: ".", Test: "test_add"}}, false)

	hits, misses := eventsOf[domainevent.StoreHits](&heard), eventsOf[domainevent.StoreMissOfTests](&heard)
	if problem != "" || len(hits) != 1 || hits[0].Store != "tests" || len(misses) != 0 {
		t.Errorf("store hits %v, misses %v, problem %q; want one hit of the tests", hits, misses, problem)
	}
}
