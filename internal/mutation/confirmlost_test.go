package mutation

import (
	"fmt"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// lostGreen leaves every mutant green, so none is caught: ConfirmLost runs
// each candidate alone and confirms nothing.
type lostGreen struct{ fingerprinted }

func (lostGreen) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"true"}
}

func (lostGreen) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"true"}
}

func (lostGreen) Parse([]byte) (lang.Result, string) { return lang.Green, "" }

// ConfirmLost emits one LostConfirmed event with the candidate, tried and
// confirmed counts and the elapsed time (#549): here three candidates none of
// which stands, so all three are tried and none confirmed.
func TestConfirmLostLogsOneLine(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy": "a() {\n\techo 1\n}\nb() {\n\techo 2\n}\nc() {\n\techo 3\n}\n",
	})
	c := runner.LoadConfig()
	heard := hear(&c)
	mutant := func(line int) lang.Mutant {
		return lang.Mutant{File: "calc.toy", Line: line, Mutator: "statement/remove", Diff: fmt.Sprintf("@@ -%d +%d @@\n-\techo %d\n+:\n", line, line, (line+1)/3)}
	}
	candidates := []lang.Mutant{mutant(2), mutant(5), mutant(8)}
	units := func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: ".", Test: "test_x"}} }

	confirmed, problem := ConfirmLost(git.Adapter{}, lostGreen{}, c, root, nil, candidates, units)

	if problem != "" || len(confirmed) != 0 {
		t.Fatalf("confirmed %v, problem %q; want none", confirmed, problem)
	}
	events := eventsOf[domainevent.LostConfirmed](heard)
	if len(events) != 1 {
		t.Fatalf("got %d lost-confirm events, want 1", len(events))
	}
	if e := events[0]; e.Candidates != 3 || e.Tried != 3 || e.Confirmed != 0 || e.Took < 0 {
		t.Errorf("got %+v, want candidates 3, tried 3, confirmed 0, a time", e)
	}
}
