package refactor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// Before the cycle-end gate, check calls UnchangedSince without
// ChangedTestsSince: the runs of that judging name the route of changed tests
// too (#1463).
func TestUnchangedSinceLogsItsRouteItself(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	judge.OfLost(LostByChangedTests(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc))

	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	runs := 0
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec struct{ Msg, Route string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg != "pass 1 run" {
			continue
		}
		runs++
		if rec.Route != "changed-tests-since" {
			t.Errorf("a pass 1 run line has route %q, want changed-tests-since", rec.Route)
		}
	}
	if runs == 0 {
		t.Errorf("no pass 1 run line in %s", b)
	}
}
