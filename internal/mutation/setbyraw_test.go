package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// TestSetByHelperReportGivesItBesideAFailingRerunAlone (#1605): the
// helper's own report, as read before the rerun alone of its timed-out
// mutant, comes back beside the problem of a rerun the deadline cuts off,
// so the verdicts the helper gave are not lost; the problem stays.
func TestSetByHelperReportGivesItBesideAFailingRerunAlone(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	var runs []lang.PassOneRun
	l := failingAlone{deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}, nil}, &runs}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	units := []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}}

	_, raw, problem := setByAsking(port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem == "" {
		t.Fatal("no problem; want the failing rerun alone's")
	}
	if string(raw) != "e e1\nk k1\nt t1\n" {
		t.Errorf("raw = %q; want the helper's report", raw)
	}
}
