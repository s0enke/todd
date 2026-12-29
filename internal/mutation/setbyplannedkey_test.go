package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// plannedKeyed is SetBy's run of add with a selection from a map in which
// test_add ran the mutant's line, after a report stored under the run's
// own argv plus suffix (#1094, #1362).
func plannedKeyed(t *testing.T, suffix, stored string) (map[lang.Mutant]bool, string) {
	t.Helper()
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	s := BoundSelection(testruntest.MapOf(cov), tr, c, root, nil, SelectionFacts{})
	c.Outcomes.Start(git.Adapter{}, c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := s.run(".", []string{"add"}).Mutation(".", []string{"add"})
		return append(argv, "pass-one helper "+l.PassOneFingerprint()+suffix)
	}, []byte(stored))
	return setByAnswering(l, s, c, parseStatus("e"), root, ".", nil, []string{"add"})
}

// TestSetPassOnePlannedKeyIsApart through SetBy (#1362): a report stored
// under a listing run's key does not answer a planned run (#1094). The
// helper runs test_add with the selection's limit for its 1 s (Q84).
func TestSetByPassOnePlannedKeyIsApart(t *testing.T) {
	set, problem := plannedKeyed(t, "", "e stale\n")

	if problem != "" || !slices.Equal(setIDs(set), []string{"test_add-12s"}) {
		t.Errorf("set %v, problem %q; want the helper's own answer, not the listing run's stored report", setIDs(set), problem)
	}
}

// TestSetPassOnePlannedKeyIsReused through SetBy (#1362): a report stored
// under the planned key answers the next run without the helper (#1094).
func TestSetByPassOnePlannedKeyIsReused(t *testing.T) {
	set, problem := plannedKeyed(t, " planned", "e stored\n")

	if problem != "" || !slices.Equal(setIDs(set), []string{"stored"}) {
		t.Errorf("set %v, problem %q; want the stored planned report", setIDs(set), problem)
	}
}
