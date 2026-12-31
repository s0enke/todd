package runwire

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
// run config of the question: its log has the line of the map (#1728).
func TestWiredBrokerUsesTheVCSAndTheConfigOfTheQuestion(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	c := runner.LoadConfig()
	c.Log = filepath.Join(t.TempDir(), "log.jsonl")
	asked := 0

	runner.WiredBroker{Kept: &testruntest.KeptMaps{}}.For(ignoredAsked{asked: &asked}, toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, c).Map(testrun.MapQ{Root: root})

	if asked == 0 {
		t.Error("the chain did not ask the VCS port of the question")
	}
	if b, _ := os.ReadFile(c.Log); !strings.Contains(string(b), `"msg":"coverage map"`) {
		t.Errorf("the log of the config is %q, want the line of the coverage map", b)
	}
}
