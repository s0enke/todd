package judge

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestTransition(t *testing.T) {
	notRun := State{}
	red := State{Result: lang.Red}
	green := State{Result: lang.Green}
	amber := func(cause string) State { return State{Result: lang.Amber, Cause: cause} }
	next := func(n Next) Outcome { return Outcome{Next: n} }
	// allow is an allow whose tests ended in after: result or result/cause (#173).
	allow := func(cause, after string) Outcome {
		return Outcome{Verdict: Verdict{Verdict: "allow", Cause: cause, After: after}}
	}
	deny := func(cause string) Outcome { return Outcome{Verdict: Verdict{Verdict: "deny", Cause: cause}} }
	// units is s with these results of package p (test name, passed, ...).
	units := func(s State, results ...any) State {
		s.Units = map[lang.UnitID]bool{}
		for i := 0; i < len(results); i += 2 {
			s.Units[lang.UnitID{"p", results[i].(string)}] = results[i+1].(bool)
		}
		return s
	}
	// tree is s with these unit results; ("p", "") is a package p whose tests do not build.
	tree := func(s State, u map[lang.UnitID]bool) State { s.Units = u; return s }
	pBroken := map[lang.UnitID]bool{{"p", ""}: false}
	areaFails := map[lang.UnitID]bool{{"p", ""}: false, {"q", "TestArea"}: false}
	areaPassed := map[lang.UnitID]bool{{"p", ""}: false, {"q", "TestArea"}: true}

	for _, tc := range []struct {
		kind          lang.Kind
		before, after State
		want          Outcome
	}{
		// Production edits: before first.
		{lang.Production, notRun, notRun, next(RunBefore)},
		{lang.Production, red, notRun, next(RunAfter)},
		{lang.Production, red, red, allow("red", "red")},
		{lang.Production, red, amber("compile-error"), allow("red", "amber/compile-error")},
		{lang.Production, red, green, next(OverImplementedGate)},
		// Per unit on red (Q67): no test that passed before may fail after.
		{lang.Production, units(red, "TestSub", false), units(red, "TestSub", false, "TestAdd", false), next(RunBeforeFailed)},
		{lang.Production, units(red, "TestSub", false, "TestAdd", true), units(red, "TestSub", false, "TestAdd", false), deny("breaks-passing-test")},
		{lang.Production, units(red, "TestAdd", false), units(red, "TestAdd", false), allow("red", "red")},
		{lang.Production, units(red, "TestSub", false), units(red, "TestSub", false, "TestAdd", true), allow("red", "red")},
		// A package whose tests do not build after counts as failing (#221): "" is the package.
		{lang.Production, units(red, "", false, "TestSub", false, "TestAdd", true), units(red, "", false), deny("breaks-build")},
		{lang.Production, units(red, "", false, "TestAdd", false), units(red, "", false), allow("red", "red")},
		{lang.Production, State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", ""}: false, {"q", "TestMul"}: true}}, units(red, "", false), allow("red", "red")},
		// Amber from broken code allows every edit that does not end green (ADR 0009).
		{lang.Production, amber("compile-error"), notRun, next(RunAfter)},
		{lang.Production, amber("compile-error"), red, allow("amber", "red")},
		{lang.Production, amber("compile-error"), amber("compile-error"), allow("amber", "amber/compile-error")},
		{lang.Production, amber("compile-error"), green, deny("amber-passes")},
		{lang.Production, amber("zero-tests"), notRun, deny("amber/zero-tests")},
		{lang.Production, amber("timeout"), notRun, deny("amber/timeout")},
		{lang.Production, amber("panic"), notRun, next(RunAfter)},
		{lang.Production, amber("panic"), green, deny("amber-passes")},
		{lang.Production, amber("panic"), amber("zero-tests"), deny("amber/zero-tests")},
		{lang.Production, amber("compile-error"), amber("timeout"), deny("amber/timeout")},
		{lang.Production, amber("panic"), red, allow("amber", "red")},
		{lang.Production, amber("compile-error"), amber("panic"), allow("amber", "amber/panic")},
		// Amber compares per unit too (#222); a package that did not build before protects nothing.
		{lang.Production, tree(amber("compile-error"), pBroken), tree(amber("compile-error"), areaFails), next(RunBeforeFailed)},
		{lang.Production, tree(amber("compile-error"), areaPassed), tree(amber("compile-error"), areaFails), deny("breaks-passing-test")},
		{lang.Production, tree(amber("compile-error"), map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestAdd"}: false}), tree(red, map[lang.UnitID]bool{{"p", "TestAdd"}: false}), allow("amber", "red")},
		{lang.Production, tree(amber("compile-error"), map[lang.UnitID]bool{{"p", ""}: false, {"q", ""}: false, {"q", "TestArea"}: true}), tree(amber("compile-error"), map[lang.UnitID]bool{{"p", ""}: false, {"q", ""}: false}), deny("breaks-build")},
		{lang.Production, green, notRun, next(RunAfter)},
		{lang.Production, green, red, deny("refactor-breaks-tests")},
		{lang.Production, green, amber("panic"), deny("refactor-breaks-tests")},
		{lang.Production, green, green, next(RefactorCheck)},
		// Test edits: after first, before only when after is green.
		{lang.Test, notRun, notRun, next(RunAfter)},
		{lang.Test, notRun, State{Result: lang.Red, Weakened: Allow("red")}, allow("red", "red")},
		{lang.Test, notRun, amber("compile-error"), allow("amber", "amber/compile-error")},
		{lang.Test, notRun, amber("panic"), allow("amber", "amber/panic")},
		{lang.Test, notRun, amber("zero-tests"), deny("amber/zero-tests")},
		{lang.Test, notRun, amber("timeout"), deny("amber/timeout")},
		{lang.Test, notRun, green, next(RunBefore)},
		{lang.Test, red, green, deny("test-passes")},
		{lang.Test, amber("panic"), green, deny("test-passes")},
		{lang.Test, amber("compile-error"), green, deny("test-passes")},
		{lang.Test, green, green, next(TestRefactorCheck)},
		// A step of a removal, red or its end, is judged against the last green,
		// whatever the result before it: the tests before are not run (#1028).
		{lang.Test, notRun, State{Result: lang.Red, RemovalTests: true, Weakened: Allow("red")}, next(RemovalStep)},
		{lang.Test, notRun, State{Result: lang.Green, RemovalTests: true}, next(RemovalStep)},
		{lang.Test, red, State{Result: lang.Green, RemovalTests: true}, next(RemovalStep)},
		{lang.Test, green, State{Result: lang.Green, RemovalTests: true}, next(RemovalStep)},
		// A test edit reaching green while production is the last green's is judged
		// against the last green, not denied test-passes (#1104, Q116).
		{lang.Test, red, State{Result: lang.Green, ProdAtLastGreen: true}, next(TestLastGreen)},
		{lang.Test, amber("compile-error"), State{Result: lang.Green, ProdAtLastGreen: true}, next(TestLastGreen)},
		// A test edit reaching green that puts every test it touches back to the
		// last green leaves the cycle's production to the cycle-end gates (#1147).
		{lang.Test, red, State{Result: lang.Green, TestsBackToLastGreen: true}, next(OverImplementedGate)},
		{lang.Test, amber("compile-error"), State{Result: lang.Green, TestsBackToLastGreen: true}, next(OverImplementedGate)},
	} {
		name := fmt.Sprintf("%v/%+v->%+v", tc.kind, tc.before, tc.after)
		got := Transition(tc.kind, tc.before, tc.after)
		got.Verdict.Reason = "" // prose is not compared (ADR 0002)
		if got != tc.want {
			t.Errorf("%s: got %+v, want %+v", name, got, tc.want)
		}
	}
}

// A build break names the package and the tests that passed, and the way
// out: edits in compiling order or a refactoring tool (#221).
func TestBuildBreakReason(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", ""}: false, {"p", "TestAdd"}: true}}
	after := State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"p", ""}: false}}

	got := Transition(lang.Production, before, after).Verdict.Reason

	for _, want := range []string{"TestAdd", "compiles", "refactoring tool"} {
		if !strings.Contains(got, want) {
			t.Errorf("reason %q should contain %q", got, want)
		}
	}
}

// A build break names the packages whose tests no longer build, from the
// structured units, in name order (#1132).
func TestBuildBreakNamesUnbuiltPackages(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{
		{"example.com/b", ""}: false, {"example.com/b", "TestAdd"}: true, {"example.com/a", ""}: false, {"example.com/a", "TestSub"}: true,
	}}
	after := State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"example.com/b", ""}: false, {"example.com/a", ""}: false}}

	for range 20 {
		got := Transition(lang.Production, before, after).Verdict.Reason

		if !strings.Contains(got, "the tests of example.com/a, example.com/b from building") {
			t.Fatalf("reason %q should name the unbuilt packages in name order", got)
		}
	}
}

// A deny names the broken tests in name order, whatever the map order.
func TestBreaksPassingNamesInOrder(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{}}
	for _, name := range []string{"TestA", "TestB", "TestC", "TestD", "TestE", "TestF", "TestG", "TestH", "TestI"} {
		before.Units[lang.UnitID{"p", name}] = true
		after.Units[lang.UnitID{"p", name}] = false
	}

	for range 20 {
		got := Transition(lang.Production, before, after).Verdict.Reason

		if !strings.Contains(got, "TestA, TestB, TestC, TestD, TestE, TestF, TestG, TestH, TestI") {
			t.Fatalf("reason %q should name the broken tests in name order", got)
		}
	}
}

// The units that failed after with no result before rerun on the tree
// before (Q67), in package and test order.
func TestRerunBefore(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestSub"}: false, {"p", "TestMul"}: true}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{
		{"q", "TestAdd"}: false, {"p", "TestAdd"}: false, {"p", "TestSub"}: false, {"p", "TestMul"}: false, {"p", "TestDiv"}: true,
	}}

	got := RerunBefore(before, after)

	want := []lang.Unit{{Package: "p", Test: "TestAdd"}, {Package: "q", Test: "TestAdd"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The runs of one check, in order, settle on one result: a final run's
// (the dirty tests red, Q59; a failed build, #197), else the last one's
// (#222). No affected test is a green run (#194).
func TestSettle(t *testing.T) {
	red := Run{Result: lang.Red}
	green := Run{Result: lang.Green}
	final := func(r Run) Run { r.Final = true; return r }
	amber := func(cause string) Run { return Run{Result: lang.Amber, Cause: cause} }

	for _, tc := range []struct {
		name  string
		runs  []Run
		want  lang.Result
		cause string
	}{
		{"dirty tests red, affected green", []Run{final(red), green}, lang.Red, ""},
		{"dirty tests green, affected red", []Run{green, {Result: lang.Red, Cause: "x"}}, lang.Red, "x"},
		{"dirty tests green, none affected", []Run{green, green}, lang.Green, ""},
		{"build failed, affected red", []Run{amber("compile-error"), final(amber("compile-error")), red}, lang.Amber, "compile-error"},
		{"no dirty test, affected time out", []Run{amber("compile-error"), amber("timeout")}, lang.Amber, "timeout"},
		{"dirty tests time out, none affected", []Run{amber("timeout"), green}, lang.Green, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, cause := Settle(tc.runs)
			if r != tc.want || cause != tc.cause {
				t.Errorf("got %v/%q, want %v/%q", r, cause, tc.want, tc.cause)
			}
		})
	}
}

// After the rerun, before holds its results; a rerun unit without one did
// not pass (Q67: tests whose package did not build before are unprotected).
func TestReran(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestSub"}: false}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestSub"}: false, {"p", "TestAdd"}: false, {"p", "TestMul"}: false}}

	got := Reran(before, after, map[lang.UnitID]bool{{"p", "TestAdd"}: true})

	want := map[lang.UnitID]bool{{"p", "TestSub"}: false, {"p", "TestAdd"}: true, {"p", "TestMul"}: false}
	if got.Result != lang.Red || !reflect.DeepEqual(got.Units, want) {
		t.Errorf("got %v %v, want red %v", got.Result, got.Units, want)
	}
}

// A package whose tests do not build after reruns whole; before keeps each
// test's result, so the tests that passed there are known (#246).
func TestReranKeepsEveryResult(t *testing.T) {
	before := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestSub"}: false}}
	after := State{Result: lang.Red, Units: map[lang.UnitID]bool{{"p", "TestSub"}: false, {"q", ""}: false}}

	got := Reran(before, after, map[lang.UnitID]bool{{"q", "TestArea"}: true})

	want := map[lang.UnitID]bool{{"p", "TestSub"}: false, {"q", ""}: false, {"q", "TestArea"}: true}
	if !reflect.DeepEqual(got.Units, want) {
		t.Errorf("got %v, want %v", got.Units, want)
	}
}
