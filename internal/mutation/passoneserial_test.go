package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
)

// An adapter whose timeouts count as kills runs pass one's packages one at
// a time (Q106, #1427): a load timeout there would be a false allow.
func TestPassOneMappedRunsAPlainAdaptersPackagesOneAtATime(t *testing.T) {
	f := &inFlight{}
	targets := map[string]cycle.Target{"a": {Whole: true}, "b": {Whole: true}}
	r := mappedRuns{
		none:  func(string, []string) bool { return false },
		reach: func(string) map[string]bool { return nil },
		mapped: func(*outcomes.Check, string, []string, string, map[string]string) ([]lang.Mutant, string) {
			return nil, ""
		},
		plain: func(string, cycle.Target) ([]lang.Mutant, string) {
			f.run()
			return nil, ""
		},
	}

	_, slots := slotsOf(toy.Toy{}, runner.Config{})
	passOneMappedIn(base.Kept, git.Adapter{}, targets, toy.Toy{}, slots, runner.Config{}, t.TempDir(), nil, r)

	if f.max != 1 {
		t.Errorf("%d package runs at once, want 1", f.max)
	}
}
