package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A planned run's report is keyed apart from a listing run's (#1094): a
// report the helper stored for the same mutator before #1094 ran each mutant
// against every selected test, so a run with a map does not take it.
func TestSetPassOnePlannedKeyIsApart(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: tr, t: tr, tests: []string{"test_add"}, limit: time.Minute, cov: cov}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := tool.Mutation(".", []string{"add"})
		return append(argv, "pass-one helper "+l.PassOneFingerprint())
	}, []byte("e stale\n"))

	set, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"add"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"test_add-1m0s"}) {
		t.Errorf("set %v, problem %q; want the helper's own answer, not the listing run's stored report", setIDs(set), problem)
	}
}

// A planned run's report is keyed by the helper's suffix, its fingerprint and
// "planned" (#1094): a report stored under that key answers the next run
// without the helper.
func TestSetPassOnePlannedKeyIsReused(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: tr, t: tr, tests: []string{"test_add"}, limit: time.Minute, cov: cov}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := tool.Mutation(".", []string{"add"})
		return append(argv, "pass-one helper "+l.PassOneFingerprint()+" planned")
	}, []byte("e stored\n"))

	set, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"add"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"stored"}) {
		t.Errorf("set %v, problem %q; want the stored planned report", setIDs(set), problem)
	}
}
