package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit that passes at once on a tree that was red or amber names
// the units that failed before it (#802), tests by name like breaksPassing,
// a package whose tests did not build as such; with none known, the reason
// stays as it was.
func TestTestPassesNamesWhatFailedBefore(t *testing.T) {
	const reason = "test passes without new code: a new or changed test must fail on an assertion first"
	green := State{Result: lang.Green, Units: map[lang.UnitID]bool{{"p", "TestNew"}: true}}
	for name, c := range map[string]struct {
		before State
		want   string
	}{
		"red, tests failed": {State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestY"}: false, {"p", "TestX"}: false, {"p", "TestOK"}: true}}, reason + "; before the edit these failed: TestX, TestY"},
		"red, none known":   {State{Result: lang.Red}, reason},
		"did not build":     {State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"p", ""}: false}}, reason + "; before the edit these failed: p (does not build)"},
	} {
		t.Run(name, func(t *testing.T) {
			got := Transition(lang.Test, c.before, green).Verdict

			if got.Cause != "test-passes" || got.Reason != c.want {
				t.Errorf("got %s %q, want test-passes %q", got.Cause, got.Reason, c.want)
			}
		})
	}
}
