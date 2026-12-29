package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selection that knows that the check has no map asks for no unmutated
// results: each ask would repeat the coverage run that failed (#1789). The run
// goes through the wrapper (#1791).
func TestSetByAskingNothingAfterAMapProblem(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var runs []lang.PassOneRun
	l := newFallingBack(t.TempDir(), &runs)
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	s := BoundSelection(&testruntest.Maps{A: testrun.MapA{Problem: "the coverage run failed (exit 1)"}}, l, c, root, nil, SelectionFacts{})
	port := &testruntest.Maps{}

	set, problem := setByAsking(nil, port, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", nil, nil)

	if problem != "" || !reflect.DeepEqual(setIDs(set), []string{"w1"}) {
		t.Errorf("set %v, problem %q; want w1 and none", setIDs(set), problem)
	}
	if len(runs) != 0 {
		t.Errorf("helper runs %+v, want none", runs)
	}
	if len(port.Asked) != 0 {
		t.Errorf("asked %+v, want nothing", port.Asked)
	}
}
