package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// sharedRunBroken is a lastGreenRun whose each pass one has a problem.
type sharedRunBroken struct{ *sharedRunFake }

func (f sharedRunBroken) passOne(targets map[string]cycle.Target, l lang.Language, c runner.Config, root string, after map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	_, _ = f.sharedRunFake.passOne(targets, l, c, root, after, keep)
	return nil, "broken"
}

// A problem of the shared pass one leaves each file its own: a later
// file's problem doesn't take the place of an earlier file's verdict
// (#1799).
func TestSharedRunWithAProblemLeavesEachFileItsOwn(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": sinceCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
	}}
	broken := sharedRunBroken{&sharedRunFake{}}

	run := sharedRun(broken, toy.Toy{}, runner.Config{}, root, map[string]string{}, cov, []editedTests{{".", []string{"test_add"}}, {".", []string{"test_sub"}}})

	if run != lastGreenRun(broken) || len(broken.targets) != 1 {
		t.Errorf("got %#v after %d pass ones, want the files' own run after 1", run, len(broken.targets))
	}
}
