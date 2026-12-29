package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// setByLister is a selection's language that runs only some tests and
// lists its own run's mutants (a listingMutator), as diff mode's does: its
// listing writes L9 alone.
type setByLister struct{ testsRunning }

func (setByLister) Listing() lang.Language {
	return rerunning{argv: []string{"sh", "-c", "printf 'k L9\\n' > report"}, report: "report"}
}

// SetBy's pass-one helper gets the listing of the selection's language when
// it lists its own run's mutants (#1102, #1362), as a diff-mode run does.
func TestSetByHelperTakesTheSelectionsListing(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e e1\\n' > report"}}}, "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", &got}
	sl := setByLister{testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}}
	var _ lang.TestsMutator = sl
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}

	if _, problem := setByAnswering(l, BoundSelection(testruntest.MapOf(lang.CoverageMap{}), sl, c, root, nil, SelectionFacts{}), c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	if string(got.Listing) != "k L9\n" {
		t.Errorf("helper's listing %q, want the selection's language's: k L9", got.Listing)
	}
}
