package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// chance is toy whose units run fails while marker is missing, and makes
// it: a run that fails by chance under load passes when it runs again. Its
// fingerprint lets a check store its runs (outcomes.Fingerprinter), as
// Go's does.
type chance struct {
	toy.Toy
	marker string
}

func (k chance) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sh", "-c", `if [ -e "$1" ]; then echo pass test_add; else touch "$1"; echo fail test_add; fi`, "sh", k.marker}
}

func (chance) Fingerprint() []string { return []string{"echo", "chance"} }

// A confirmation run (Q89, #549) takes no stored run: it runs again, and
// its result replaces the stored one, so a failure by chance stays no
// detection in the next check.
func TestConfirmRunsPastTheStore(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	q := testrun.OutcomeQ{Root: root, Units: []lang.Unit{{Package: ".", Test: "test_add"}}}

	first := Outcomes(git.Adapter{}, k, c).Outcome(q)
	stored := Outcomes(git.Adapter{}, k, c).Outcome(q)
	c.Confirm = true
	confirmed := Outcomes(git.Adapter{}, k, c).Outcome(q)
	c.Confirm = false
	if err := os.Remove(k.marker); err != nil { // a run now would fail
		t.Fatal(err)
	}
	next := Outcomes(git.Adapter{}, k, c).Outcome(q)

	if first.Result != lang.Red || stored.Result != lang.Red || confirmed.Result != lang.Green || next.Result != lang.Green {
		t.Errorf("runs %v, %v, confirmed %v, next %v; want red, the stored red, green, the stored green", first, stored, confirmed, next)
	}
}

// A confirmation run runs alone (Q89): it waits for the runs in flight,
// as Q77's rerun of a timeout does.
func TestConfirmRunsAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := LoadConfig()
	c.Confirm = true
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	Alone.RLock() // a run in flight
	done := make(chan struct{})
	go func() {
		defer close(done)
		Outcomes(git.Adapter{}, k, c).Outcome(testrun.OutcomeQ{Root: root, Units: units})
	}()

	waitsForAlone(t, done, "the confirmation ran beside a run in flight")
	Alone.RUnlock()
	<-done
}

// Any other run goes beside the runs in flight; only a rerun waits (#397).
func TestRunsBesideRunsInFlight(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	Alone.RLock() // a run in flight
	done := make(chan struct{})
	go func() {
		defer close(done)
		Outcomes(git.Adapter{}, k, LoadConfig()).Outcome(testrun.OutcomeQ{Root: root, Units: units})
	}()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Error("the run waited for a run in flight")
	}
	Alone.RUnlock()
	<-done
}
