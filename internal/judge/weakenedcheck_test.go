package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit that ends red asks for the weakened-test check before any
// other rule (Q71, #1338). Its deny is the verdict; its allow leaves the edit
// to the rules for red. An edit that ends amber or green does not ask for it.
func TestTransitionWeakenedCheck(t *testing.T) {
	lost := Denied("test-weakened", "a lost mutant")
	done := Allow("red")
	broken := map[lang.UnitID]bool{{"p", "TestOther"}: false}
	passed := State{Units: map[lang.UnitID]bool{{"p", "TestOther"}: true}}
	dirty := map[lang.UnitID]bool{{"p", "TestNew"}: true}
	for _, tc := range []struct {
		name          string
		before, after State
		want          Outcome
	}{
		{"red", State{}, State{Result: lang.Red}, Outcome{Next: WeakenedCheck}},
		{"red, a step of a removal", State{}, State{Result: lang.Red, RemovalTests: true}, Outcome{Next: WeakenedCheck}},
		{"red, another test broken", passed, State{Result: lang.Red, Units: broken, Dirty: dirty}, Outcome{Next: WeakenedCheck}},
		{"a mutant lost", State{}, State{Result: lang.Red, Weakened: lost}, final(lost)},
		{"a mutant lost in a step of a removal", State{}, State{Result: lang.Red, RemovalTests: true, Weakened: lost}, final(lost)},
		{"a mutant lost, another test broken", passed, State{Result: lang.Red, Units: broken, Dirty: dirty, Weakened: lost}, final(lost)},
		{"none lost", State{}, State{Result: lang.Red, Weakened: done}, final(Verdict{Verdict: "allow", Cause: "red", After: "red"})},
		{"none lost in a step of a removal", State{}, State{Result: lang.Red, RemovalTests: true, Weakened: done}, Outcome{Next: RemovalStep}},
		{"amber", State{}, State{Result: lang.Amber, Cause: "compile-error"}, final(Verdict{Verdict: "allow", Cause: "amber", After: "amber/compile-error"})},
		{"green", State{}, State{Result: lang.Green}, Outcome{Next: RunBefore}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Transition(lang.Test, tc.before, tc.after); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
