package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// sinceCommented is sinceTests with a comment in test_sub.
var sinceCommented = strings.Replace(sinceTests, "test_sub() {\n", "test_sub() {\n\t# why\n", 1)

// An edit of a test file whose test has only a comment more than at the last
// green changes no test (Q85, #1582): its judging starts no pass one.
func TestChangedTestsSinceEditedFileWithAComment(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceCommented)
	c := headConfig()
	heard := hear(&c)

	got := ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, commentedTests{}, c, root, "calc_test.toy", sinceCommented+"# end\n")

	if len(eventsOf[domainevent.ChangedTestsSinceJudged](heard)) == 0 {
		t.Fatal("heard no judging of the changed tests")
	}
	if runs := eventsOf[domainevent.PassOneRunPlanned](heard); got.Verdict != "allow" || len(runs) != 0 {
		t.Errorf("got %+v and pass one runs %+v, want allow and no pass one run", got, runs)
	}
}

// So does the judging against the last green from a broken tree (#1104):
// with no unit that passes, a changed test would be a todd-error.
func TestLastGreenRunByEditedFileWithAComment(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	c := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun {
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), commentedTests{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := lastGreenRunBy(runwire.Broker, runwire.Kept, git.Adapter{}, commentedTests{}, c, root, "calc_test.toy", sinceCommented, none)

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
}
