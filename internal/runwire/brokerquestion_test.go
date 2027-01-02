package runwire

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// ignoredAsked is git, and counts the questions for the ignored files, which
// each shadow copy asks.
type ignoredAsked struct {
	git.Adapter
	asked *int
}

func (a ignoredAsked) IgnoredBy(root, patterns string) map[string]bool {
	*a.asked++
	return a.Adapter.IgnoredBy(root, patterns)
}

// The chain of the broker asks the VCS port of the question and runs with the
// run config of the question: its listener hears of the map (#1728).
func TestWiredBrokerUsesTheVCSAndTheConfigOfTheQuestion(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	c := runner.LoadConfig()
	var heard domaineventtest.Memory
	c.Events = &heard
	asked := 0

	WiredBroker{Kept: &testruntest.KeptMaps{}}.For(ignoredAsked{asked: &asked}, toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, c).Map(testrun.MapQ{Root: root})

	if asked == 0 {
		t.Error("the chain did not ask the VCS port of the question")
	}
	if len(eventsOf[domainevent.CoverageMapRan](&heard)) == 0 {
		t.Errorf("the listener of the config heard %+v, want the run of the coverage map", heard.Events())
	}
}
