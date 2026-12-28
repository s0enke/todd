package mutation

import (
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

// unresolvingPassOne is a toy with a pass-one helper that is no
// lang.Resolver. Its helper's report has e1 escaped and k1 killed, and none
// timed out.
type unresolvingPassOne struct{ fingerprinted }

func (unresolvingPassOne) PassOneFor(lang.PassOneRun) lang.Language {
	return resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}
}

func (unresolvingPassOne) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (unresolvingPassOne) PassOneFingerprint() string { return "fp" }

// A language that is no lang.Resolver reruns no unconfirmed mutant, so with
// none timed out the run gives its answer and no report before it (#2149).
func TestSetByAskingGivesNoReportWithoutAResolver(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	l := unresolvingPassOne{}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	units := []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second}}
	port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}}
	known := func(b []byte) { t.Errorf("report %q known; want none", b) }

	set, problem := setByAsking(known, port, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) {
		t.Errorf("set %v, problem %q; want e1, none", setIDs(set), problem)
	}
}
