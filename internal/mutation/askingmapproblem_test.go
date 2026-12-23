package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selection that knows that the check has no map asks for no unmutated
// results: each ask would repeat the coverage run that failed. The run goes
// on with no CPU limit (#1789).
func TestSetByAskingNothingAfterAMapProblem(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	var runs []lang.PassOneRun
	l := askingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, &runs}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	s := NewSelection(l, c, root, SelectionFacts{MapProblem: "the coverage run failed (exit 1)"})
	port := &testruntest.Maps{}

	set, _, problem := setByAsking(port, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", nil, nil)

	if problem != "" || !reflect.DeepEqual(setIDs(set), []string{"e1"}) {
		t.Errorf("set %v, problem %q; want e1 and none", setIDs(set), problem)
	}
	if len(runs) != 1 || runs[0].CPULimit != 0 {
		t.Errorf("helper runs %+v, want one with no CPU limit", runs)
	}
	if len(port.Asked) != 0 {
		t.Errorf("asked %+v, want nothing", port.Asked)
	}
}
