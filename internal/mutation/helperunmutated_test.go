package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// recordingPassOne is a deferringPassOne whose helper also leaves u1
// unconfirmed. It records each run its helper gets and each rerun alone that
// Planned plans.
type recordingPassOne struct {
	deferringPassOne
	reruns *[]lang.MutationRun
}

func (r recordingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	h := r.deferringPassOne.PassOneFor(run)
	if run.Reruns == "alone" {
		return h
	}
	return resolveRun{script: "printf 'e e1\\nk k1\\nt t1\\nu u1\\n' > report"}
}

func (r recordingPassOne) Planned(argv []string, run lang.MutationRun) []string {
	*r.reruns = append(*r.reruns, run)
	return r.deferringPassOne.Planned(argv, run)
}

// The helper's run and each rerun alone, the helper's of t1 and the
// mutator's of u1, take "the tests are checked" and the time limit from the
// core's values (#1788): no prepare run left a file here.
func TestHelperSetTakesTheUnmutatedValues(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	var runs []lang.PassOneRun
	var reruns []lang.MutationRun
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "exit 3"}
	l := recordingPassOne{deferringPassOne{preparingPassOne{base, nil}, &runs}, &reruns}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	pl := helperRun{unmutated: unmutated{checked: true, limit: 24 * time.Second}}

	_, _, _, problem := helperSet(git.Adapter{}, l, l, resolveRun{}, c, parseStatus("e"), root, ".", nil, nil, nil, pl)

	if problem != "" {
		t.Fatal(problem)
	}
	if len(runs) != 2 || runs[1].Reruns != "alone" {
		t.Fatalf("helper runs %+v; want the package's, then t1's rerun alone", runs)
	}
	for _, run := range runs {
		if !run.Checked || run.Limit != 24*time.Second {
			t.Errorf("helper run (reruns %q) checked %v, limit %v; want checked, 24s", run.Reruns, run.Checked, run.Limit)
		}
	}
	if len(reruns) != 1 || reruns[0].Mutant != "u1" || reruns[0].Limit != 24*time.Second {
		t.Errorf("reruns alone %+v; want u1's at 24s", reruns)
	}
}
