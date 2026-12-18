package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test edit to green from a tree that isn't green, whose touched tests are
// this cycle's, asks for their runs before it and at the last green (#1403);
// one that is not, or whose tests are back at the last green, goes as before.
func TestTransitionOwnTests(t *testing.T) {
	own := State{Result: lang.Green, OwnTests: []string{"test_sub"}}
	for _, tc := range []struct {
		name          string
		before, after State
		want          Next
	}{
		{"red before", State{Result: lang.Red}, own, OwnTestsAtLastGreen},
		{"amber before", State{Result: lang.Amber, Cause: "compile-error"}, own, OwnTestsAtLastGreen},
		{"back to the last green first", State{Result: lang.Red}, State{Result: lang.Green, OwnTests: []string{"test_sub"}, TestsBackToLastGreen: true}, OverImplementedGate},
		{"production at the last green first", State{Result: lang.Red}, State{Result: lang.Green, OwnTests: []string{"test_sub"}, ProdAtLastGreen: true}, TestLastGreen},
		{"green before", State{Result: lang.Green}, own, TestRefactorCheck},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Transition(lang.Test, tc.before, tc.after); got.Next != tc.want {
				t.Errorf("got %+v, want next %v", got, tc.want)
			}
		})
	}
	got := Transition(lang.Test, State{Result: lang.Red}, State{Result: lang.Green})
	if got.Next != Final || got.Verdict.Cause != "test-passes" {
		t.Errorf("no own tests: got %+v, want test-passes", got)
	}
}

// OwnTestsFailed sends the edit to the cycle-end gates when each touched
// test failed on the tree before it and fails at the last green's
// production on an assertion. Broken code (ADR 0009: compile-error, panic)
// can't be told whose of several touched tests it is: test-passes (#1403,
// roborev 1525; one test's: TestOwnTestsFailedBrokenCodeOfManyTests).
func TestOwnTestsFailed(t *testing.T) {
	names := []string{"test_sub", "test_mul"}
	units := func(r lang.Result, u map[lang.UnitID]bool) State { return State{Result: r, Units: u} }
	failed := units(lang.Red, map[lang.UnitID]bool{{"p", "test_sub"}: false, {"p", "test_mul"}: false})
	for _, tc := range []struct {
		name                string
		before, atLastGreen State
		gate                bool
	}{
		{"both fail on an assertion", failed, failed, true},
		{"compile-error at the last green", failed, State{Result: lang.Amber, Cause: "compile-error"}, false},
		{"panic at the last green", failed, State{Result: lang.Amber, Cause: "panic"}, false},
		{"compile-error before", State{Result: lang.Amber, Cause: "compile-error"}, failed, false},
		{"a subtest fails", failed, units(lang.Red, map[lang.UnitID]bool{{"p", "test_sub/row"}: false, {"p", "test_mul"}: false}), true},
		{"green at the last green", failed, units(lang.Green, map[lang.UnitID]bool{{"p", "test_sub"}: true, {"p", "test_mul"}: true}), false},
		{"one passes at the last green", failed, units(lang.Red, map[lang.UnitID]bool{{"p", "test_sub"}: false, {"p", "test_mul"}: true}), false},
		{"one passed before", units(lang.Red, map[lang.UnitID]bool{{"p", "test_sub"}: true, {"p", "test_mul"}: false}), failed, false},
		{"one not run at the last green", failed, units(lang.Red, map[lang.UnitID]bool{{"p", "test_sub"}: false}), false},
		{"a subtest passes at the last green", failed, units(lang.Red, map[lang.UnitID]bool{{"p", "test_sub/a"}: false, {"p", "test_sub/b"}: true, {"p", "test_mul"}: false}), false},
		{"timeout at the last green", failed, State{Result: lang.Amber, Cause: "timeout"}, false},
		{"other amber at the last green", failed, State{Result: lang.Amber, Cause: "zero-tests"}, false},
		{"red without units at the last green", failed, State{Result: lang.Red, Cause: "package-failed"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := OwnTestsFailed(names, tc.before, tc.atLastGreen)
			switch {
			case tc.gate && got.Next != OverImplementedGate:
				t.Errorf("got %+v, want the cycle-end gates", got)
			case !tc.gate && (got.Next != Final || got.Verdict.Verdict != "deny" || got.Verdict.Cause != "test-passes"):
				t.Errorf("got %+v, want deny test-passes", got)
			}
		})
	}
}
