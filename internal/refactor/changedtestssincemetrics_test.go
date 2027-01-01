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

// A production edit with a test file changed since the last green logs one
// "changed tests since" line (#1579, tech lead's review of #1588): the test
// files it judged, whether it mapped the last green first and how long that
// took, how long the whole step took, and its cause.
func TestChangedTestsSinceMetricsLine(t *testing.T) {
	for name, tc := range map[string]struct {
		root   func(*testing.T) string
		mapped bool
	}{
		"map in step": {sinceRoot, false},
		"map behind":  {behindRoot, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := tc.root(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
			c := headConfig()
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc))

			b, _ := os.ReadFile(c.Metrics)
			var got []map[string]any
			for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
				var rec map[string]any
				if err := d.Decode(&rec); err != nil {
					t.Fatal(err)
				}
				if rec["msg"] == "changed tests since" {
					got = append(got, rec)
				}
			}
			if len(got) != 1 || got[0]["tests"] != 1.0 || got[0]["last_green_mapped"] != tc.mapped || got[0]["ms"] == nil || got[0]["cause"] != "refactor" {
				t.Fatalf("changed tests since lines %v; want one: 1 test file, last_green_mapped %v, ms, cause refactor", got, tc.mapped)
			}
			// The map run spawns the toy's tests: never under a millisecond.
			if ms, _ := got[0]["map_ms"].(float64); (ms > 0) != tc.mapped {
				t.Errorf("map_ms %v; want above 0 only with the last green mapped (%v)", got[0]["map_ms"], tc.mapped)
			}
		})
	}
}
