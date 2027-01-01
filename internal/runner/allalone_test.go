package runner

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A run of all tests runs alone (#865): one already uses every core, so
// beside other mutant runs each only gets slower. It waits for the runs in
// flight, and none starts beside it.
func TestAllTestsRunAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := LoadConfig()
	c.TestTimeout = 10 * time.Second // a mutant whose run never ends waits this long (#1826)
	Alone.RLock()                    // a run in flight
	done := make(chan struct{})
	go func() {
		defer close(done)
		Outcomes(git.Adapter{}, k, c).Outcome(testrun.OutcomeQ{Root: root})
	}()

	waitsForAlone(t, done, "the run of all tests ran beside a run in flight")
	Alone.RUnlock()
	<-done
}

// Alone, a run of all tests that times out still runs once more (Q77):
// the result of that run stands. A confirmation run (Q89) runs once.
func TestRunAloneTimesOutOnce(t *testing.T) {
	for _, tc := range []struct {
		name    string
		confirm bool
		first   string
		runs    int
	}{
		{"timeout", false, "timeout", 2},
		{"no timeout", false, "", 1},
		{"confirmation", true, "timeout", 1},
	} {
		calls := 0
		r, _, _, _ := Config{Confirm: tc.confirm}.RunAlone(func() (lang.Result, string, map[lang.UnitID]bool, string) {
			calls++
			if calls == 1 {
				return lang.Amber, tc.first, nil, ""
			}
			return lang.Green, "", nil, ""
		})
		want := lang.Green
		if tc.runs == 1 {
			want = lang.Amber
		}
		if calls != tc.runs || r != want {
			t.Errorf("%s: %v after %d runs, want %v after %d", tc.name, r, calls, want, tc.runs)
		}
	}
}
