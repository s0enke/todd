package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// chance is Go whose units run fails while marker is missing, and makes
// it: a run that fails by chance under load passes when it runs again.
type chance struct {
	golang.Go
	marker string
}

func (k chance) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sh", "-c", `if [ -e "$1" ]; then echo pass; else touch "$1"; echo fail; fi`, "sh", k.marker}
}

func (chance) Parse(stdout []byte) (lang.Result, string) {
	if string(stdout) == "fail\n" {
		return lang.Red, ""
	}
	return lang.Green, ""
}

// A confirmation run (Q89, #549) takes no stored run: it runs again, and
// its result replaces the stored one, so a failure by chance stays no
// detection in the next check.
func TestConfirmRunsPastTheStore(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	units := []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}

	first, _ := UnitsOutcomeOf(k, c, root, nil, units)
	stored, _ := UnitsOutcomeOf(k, c, root, nil, units)
	c.Confirm = true
	confirmed, _ := UnitsOutcomeOf(k, c, root, nil, units)
	c.Confirm = false
	if err := os.Remove(k.marker); err != nil { // a run now would fail
		t.Fatal(err)
	}
	next, _ := UnitsOutcomeOf(k, c, root, nil, units)

	if first.Result != lang.Red || stored.Result != lang.Red || confirmed.Result != lang.Green || next.Result != lang.Green {
		t.Errorf("runs %v, %v, confirmed %v, next %v; want red, the stored red, green, the stored green", first, stored, confirmed, next)
	}
}

// A confirmation run runs alone (Q89): it waits for the runs in flight,
// as Q77's rerun of a timeout does.
func TestConfirmRunsAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := LoadConfig()
	c.Confirm = true
	units := []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
	Alone.RLock() // a run in flight
	done := make(chan struct{})
	go func() {
		defer close(done)
		UnitsOutcome(k, c, root, nil, units)
	}()

	select {
	case <-done:
		t.Error("the confirmation ran beside a run in flight")
	case <-time.After(time.Second):
	}
	Alone.RUnlock()
	<-done
}

// Any other run goes beside the runs in flight; only a rerun waits (#397).
func TestRunsBesideRunsInFlight(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n"})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	units := []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
	Alone.RLock() // a run in flight
	done := make(chan struct{})
	go func() {
		defer close(done)
		UnitsOutcome(k, LoadConfig(), root, nil, units)
	}()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Error("the run waited for a run in flight")
	}
	Alone.RUnlock()
	<-done
}
