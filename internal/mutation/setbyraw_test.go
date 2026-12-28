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
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// TestSetByAskingGivesTheReportOfAFailingRerunAlone (#1605): known gets the
// helper's report, as read before the rerun alone of its timed-out mutant,
// also when the deadline cuts that rerun off, so the verdicts the helper
// gave are not lost; the problem stays.
func TestSetByAskingGivesTheReportOfAFailingRerunAlone(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	var runs []lang.PassOneRun
	l := failingAlone{deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}, nil}, &runs}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	units := []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}}

	var reports []string
	known := func(report []byte) { reports = append(reports, string(report)) }

	_, problem := setByAsking(known, port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem == "" {
		t.Fatal("no problem; want the failing rerun alone's")
	}
	if want := []string{"e e1\nk k1\nt t1\n"}; !reflect.DeepEqual(reports, want) {
		t.Errorf("reports %q; want the helper's, once: %q", reports, want)
	}
}
