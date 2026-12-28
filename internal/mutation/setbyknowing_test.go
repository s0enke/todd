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
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The helper's report is known once, as it read, after the helper's run and
// before the rerun alone of its timed-out mutant (#2141).
func TestSetByAskingGivesTheReportBeforeTheRerunAlone(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	var runs []lang.PassOneRun
	l := deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "exit 3"}, nil}, &runs}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	units := []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}}
	var reports []string
	var after []int // the helper runs made before each call
	known := func(b []byte) {
		reports, after = append(reports, string(b)), append(after, len(runs))
	}

	set, problem := setByAsking(known, port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"e1", "t1"}) {
		t.Errorf("set %v, problem %q; want e1 and t1, none", setIDs(set), problem)
	}
	if !slices.Equal(reports, []string{"e e1\nk k1\nt t1\n"}) || !slices.Equal(after, []int{1}) || len(runs) != 2 {
		t.Errorf("reports %q known after %v of %d helper runs; want the helper's own once, after 1 of 2", reports, after, len(runs))
	}
}
