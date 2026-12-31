package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// deferringWithTimes is a deferringPassOne whose test runs give each unit a
// time and a CPU time, so a run can take the pass-one helper path (#1791).
type deferringWithTimes struct{ deferringPassOne }

func (d deferringWithTimes) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := d.deferringPassOne.ParseUnits(stdout)
	for i := range cov.Units {
		cov.Units[i].Elapsed, cov.Units[i].CPU = time.Second, time.Second
	}
	return cov, err
}

// PassOneBy of a lang.Resolver runs its packages in slots, so its helper
// defers a wall timeout to a rerun alone in place of rerunning it under the
// other packages' load (#1427): t1 escaped its rerun alone.
func TestPassOneByDefersTimeouts(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      toolRoot["calc.toy"],
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	var runs []lang.PassOneRun
	l := deferringWithTimes{deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, t.TempDir() + "/argvs"}, t.TempDir() + "/log", "echo 7 > pre"}, nil}, &runs}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}
	targets := map[string]cycle.Target{".": {Funcs: []string{"A"}}}

	_, problem := PassOneBy(runwire.Broker, git.Adapter{}, targets, l, plainSelection(l, c, root), c, root, nil, func(lang.Mutant) bool {
		return true
	})

	if problem != "" {
		t.Fatal(problem)
	}
	if len(runs) != 2 || runs[0].Reruns != "defer" || runs[1].Reruns != "alone" {
		t.Errorf("helper runs = %+v; want one that defers its timeouts, then t1's rerun alone", runs)
	}
}
