package judge

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// State is a test result as Transition reads it; the zero State is not run.
type State struct {
	Result lang.Result
	Cause  string               // why the result is amber
	Units  map[lang.UnitID]bool // whether each unit (package, test) passed; one not run is absent
	Dirty  map[lang.UnitID]bool // the units of the dirty tests' run (Q59): a test edit's red step, not a break (#755)
	// TestsAtLastGreen: every test file is the last green's (#643).
	TestsAtLastGreen bool
	// ProdAtLastGreen: every production file is the last green's, so a test
	// edit reaching green is judged against that last green (#1104).
	ProdAtLastGreen bool
	// TestsBackToLastGreen: every test function a test edit touches ends
	// with its last-green shape, or is deleted and was not at the last
	// green, so the edit takes back only tests of this cycle (#1147).
	TestsBackToLastGreen bool
	// OwnTests: the tests a test edit touches and keeps, when each it
	// touches is this cycle's (added or changed since the last green), so
	// their red step can be shown at the last green (#1403); nil otherwise.
	OwnTests []string
	// OtherTestsChanged: a test other than OwnTests was added or changed
	// since the last green, so broken code in a run of OwnTests can't be
	// told theirs (#1403); unknown counts as changed.
	OtherTestsChanged bool
	// Deletion: the edit only deletes, by the language's tokens (#1000).
	Deletion bool
	// RanDeleted: the units that ran a line the edit deleted, at the last
	// green (#1000).
	RanDeleted map[lang.UnitID]bool
	// RemovalTests: the test edit only deletes inside the tests a removal
	// broke (#1001).
	RemovalTests bool
	// RemovalJudged: whether the edit is a deletion could be told: the
	// adapter can, and the last green's map holds the file before it
	// (#1002).
	RemovalJudged bool
	// RemovalStale: the edited file, when the last green's map holds
	// another version of it, so whether the edit only deletes could not be
	// told (#1297).
	RemovalStale string
	// RemovalUnmapped: there is no last green's map of the check's
	// environment, so whether the edit only deletes could not be told (#1833).
	RemovalUnmapped bool
	// ChangedSinceLastGreen: the files that differ from the last green's
	// record, by this cycle or by git (a merge, a checkout), so a deny that
	// reads the last green can name them (#1246, #1247).
	ChangedSinceLastGreen []string
	// UpstreamMoved: those of them upstream delivered when its base under
	// the last green moved (#1254).
	UpstreamMoved []string
	// Weakened: the verdict of the weakened-test check on a test edit that
	// ends red (Q71, #1338); the zero Verdict is not run.
	Weakened Verdict
	// AddsTests: the test edit keeps every old test and adds at least one
	// (Q58).
	AddsTests bool
	// Refactor: the verdict of the test refactor check (Q56), of the
	// last-green check (#1104) or of the removal step (#1340) on a test edit;
	// the zero Verdict is not run.
	Refactor Verdict
	// Added: the verdict of the added-tests check (Q58, #1339); the zero
	// Verdict is not run.
	Added Verdict
	// EndedAtDirty: the tests do not build after a production edit on a green
	// or an amber tree, so the check of its affected tests waits for the next
	// step that builds (#606). On an amber tree the check ended at its dirty
	// run; on a green one a plain rerun may have found it (#1023). It stays
	// false on a red tree and at a checkpoint.
	EndedAtDirty bool
}

// Next is what Transition asks for after it.
type Next int

const (
	Final Next = iota // Verdict is the answer
	RunBefore
	RunAfter
	OverImplementedGate
	RefactorCheck
	TestRefactorCheck
	RemovalStep     // a step of a removal, red or its end: judged against the last green (#1001, #1028)
	TestLastGreen   // a test edit reaching green from a broken tree whose production is the last green's (#1104)
	RunBeforeFailed // the units that failed after, on the tree before (Q67)
	// OwnTestsAtLastGreen: a test edit reaching green from a broken tree
	// whose touched tests are this cycle's runs them before it and at the
	// last green's production, for OwnTestsFailed (#1403).
	OwnTestsAtLastGreen
	// WeakenedCheck: whether a test edit that ends red lost a mutant that
	// the tests it touched caught before it (Q71, #1338).
	WeakenedCheck
	// AddedCheck: whether the tests that an allowed test refactor adds
	// detect a mutant that no test detected before (Q58, #1339).
	AddedCheck
)

// Outcome of Transition: a Verdict when Next is Final.
type Outcome struct {
	Next    Next
	Verdict Verdict
}

// Transition holds every rule that picks a verdict from the test results
// before and after an edit to a file of this kind (Q60).
func Transition(kind lang.Kind, before, after State) Outcome {
	if kind == lang.Test {
		return testEdit(before, after)
	}
	switch {
	case before.Result == 0:
		return Outcome{Next: RunBefore}
	case noRed(before.Cause):
		return final(Denied("amber/"+before.Cause, "tests broke without an assertion failure, not red: make a test fail on an assertion before changing production code"))
	case after.Result == 0:
		return Outcome{Next: RunAfter}
	case before.Result == lang.Amber && after.EndedAtDirty: // the rerun of the tree before waits for the skip base (Q119)
		return final(Allowed("amber", after))
	}
	if before.Result != lang.Green {
		if o, ok := breaksPassing(before, after); ok {
			return removalOnRed(o, before, after)
		}
	}
	switch before.Result {
	case lang.Red:
		if after.Result == lang.Green {
			return Outcome{Next: OverImplementedGate}
		}
		return final(Allowed("red", after))
	case lang.Amber:
		switch {
		case after.Result == lang.Green && after.TestsAtLastGreen: // back from broken code: a refactor (#643)
			return Outcome{Next: RefactorCheck}
		case after.Result == lang.Green:
			return final(Denied("amber-passes", "this edit takes the tests from amber straight to green, so red was skipped: first fix the build so a test fails on an assertion, then make it pass"+changedHint(after)))
		case noRed(after.Cause):
			return final(Denied("amber/"+after.Cause, "after this edit the tests broke without an assertion failure and no test can say red: keep a test able to fail on an assertion"))
		}
		return final(Allowed("amber", after))
	}
	if after.Cause == "compile-error" { // a refactor may pass through broken code (#643)
		return final(Allowed("amber", after))
	}
	if v, ok := removed(after); ok && after.Result == lang.Red {
		return final(v)
	}
	if after.Result != lang.Green {
		return final(Denied("refactor-breaks-tests", "after this edit "+failedNames(after)+": a refactor must keep them passing"+removalHint(after)))
	}
	return Outcome{Next: RefactorCheck}
}

// changedHint names the files changed since the last green on a deny that
// reads it (#1246, #1247): git may have changed some of them (a merge, a
// checkout) without a check moving the record (Q86). "" with none.
func changedHint(after State) string {
	if len(after.ChangedSinceLastGreen) == 0 {
		return ""
	}
	hint := ". Changed since the last green (also by git: merge, checkout): " + strings.Join(after.ChangedSinceLastGreen, ", ")
	if len(after.UpstreamMoved) > 0 {
		hint += "; delivered by upstream: " + strings.Join(after.UpstreamMoved, ", ")
	}
	return hint
}

// removalHint is the way out of a removal that a refactor-breaks-tests
// deny names (#1002): where a deletion could be judged, an edit that does
// more is told to only delete; a deletion names the failed units that ran
// no line it deleted. "" otherwise.
func removalHint(after State) string {
	if !after.Deletion {
		if after.RemovalJudged {
			return ". Removing a feature? Make this edit only delete, then delete the tests that go red."
		}
		if after.RemovalUnmapped {
			return ". Not judged as a removal: todd has no map of the last green in this environment. Removing a feature? Make a green edit that changes production code, more than its comments (it maps the tree), then make this edit again (#1833)."
		}
		if after.RemovalStale != "" {
			return ". Not judged as a removal: " + after.RemovalStale + " differs from the last green (changed since by a commit, a checkout or another branch)."
		}
		return ""
	}
	var never []string
	for _, u := range slices.SortedFunc(maps.Keys(after.Units), func(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }) {
		if !after.Units[u] && !after.RanDeleted[u] {
			never = append(never, u[0]+" "+u[1])
		}
	}
	if len(never) == 0 {
		return ""
	}
	return ". " + strings.Join(never, ", ") + " broke but never ran the deleted lines: this edit does more than remove."
}

// removed is the allow of a removal (#1000): the edit only deletes and
// each unit that failed after it ran a line it deleted; ok is false with
// none failed.
func removed(after State) (v Verdict, ok bool) {
	var names []string
	for u, passed := range after.Units {
		switch {
		case passed:
		case !after.RanDeleted[u]:
			return v, false
		default:
			names = append(names, u[0]+" "+u[1])
		}
	}
	slices.Sort(names)
	return removalAllow(names, after), after.Deletion && len(names) > 0
}

// removalAllow is the allow of a removal that broke the tests names.
func removalAllow(names []string, after State) Verdict {
	v := Allowed("removal", after)
	v.Reason = "Removal: " + strings.Join(names, ", ") + " went red. Next: delete exactly these tests, or the lines in them that pin the removed behaviour."
	return v
}

// removalOnRed is o, breaksPassing's deny on a tree that isn't green,
// unless the edit goes on a removal (#1003): it only deletes since the
// last green, and each unit that passed before it and fails after it ran
// a line the removal deleted, or its package's tests stop building, which
// shows they named what it deleted. Then the tests it broke are named. A
// failed unit with no result before is rerun on the tree before ahead of
// the allow, after the known units had their say.
func removalOnRed(o Outcome, before, after State) Outcome {
	if o.Next != Final || !after.Deletion {
		return o
	}
	var names []string
	unknown := false
	for _, u := range slices.SortedFunc(maps.Keys(after.Units), unitOrder) {
		_, known := before.Units[u]
		switch {
		case after.Units[u]:
		case !known:
			unknown = true
		case u[1] == "": // its package's tests do not build after
			for _, b := range slices.SortedFunc(maps.Keys(before.Units), unitOrder) {
				if b[0] == u[0] && before.Units[b] {
					names = append(names, b[0]+" "+b[1])
				}
			}
		case !before.Units[u]: // failed before too
		case !after.RanDeleted[u]:
			return o
		default:
			names = append(names, u[0]+" "+u[1])
		}
	}
	if unknown {
		return Outcome{Next: RunBeforeFailed}
	}
	return final(removalAllow(names, after))
}

// unitOrder orders units by package, then test.
func unitOrder(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }

// failedNames says which units of s failed (#601): sorted, MaxListed of
// them and how many more, a package whose tests do not build as such, then
// s's amber cause; with none failing, that the tests are not green.
func failedNames(s State) string {
	var failed []string
	for u, passed := range s.Units {
		switch {
		case passed:
		case u[1] == "":
			failed = append(failed, u[0]+" (its tests do not build)")
		default:
			failed = append(failed, u[0]+" "+u[1])
		}
	}
	slices.Sort(failed)
	cause := ""
	if s.Result == lang.Amber {
		cause = " (amber/" + s.Cause + ")"
	}
	if len(failed) == 0 {
		return "the tests are not green" + cause
	}
	list := FirstNames(failed)
	return list + " fail" + cause
}

// FirstNames names the first MaxListed of names and how many more (#601,
// #1641).
func FirstNames(names []string) string {
	list := strings.Join(names[:min(len(names), MaxListed)], ", ")
	if len(names) > MaxListed {
		list += " and " + strconv.Itoa(len(names)-MaxListed) + " more"
	}
	return list
}

// breaksPassing compares unit by unit on a tree that isn't green (Q67): a
// unit that failed after the edit and passed before it denies; with none
// such, one with no result before asks for RunBeforeFailed (#418); ok is
// false when none broke.
func breaksPassing(before, after State) (o Outcome, ok bool) {
	var broken, unbuilt []string
	unknown := false
	for u, passed := range after.Units {
		was, ok := before.Units[u]
		switch {
		case passed:
		case !ok:
			unknown = true
		case u[1] == "": // the package's tests do not build after (#221)
			for b, was := range before.Units {
				if b[0] == u[0] && was {
					broken = append(broken, b[1])
					unbuilt = append(unbuilt, u[0])
				}
			}
		case was:
			broken = append(broken, u[1])
		}
	}
	if len(broken) == 0 {
		return Outcome{Next: RunBeforeFailed}, unknown
	}
	slices.Sort(broken)
	names := FirstNames(broken)
	if unbuilt != nil {
		slices.Sort(unbuilt)
		unbuilt = slices.Compact(unbuilt)
		hint := ""
		if before.Result == lang.Red { // from green an edit may pass through broken code (#643, #1703)
			hint = "; or fix the failing test first: on a green tree an edit may pass through broken code"
		}
		return final(Denied("breaks-build", "this edit stops the tests of "+strings.Join(unbuilt, ", ")+" from building, and "+names+" passed before it: order the edits so each one compiles (e.g. add the method to every type before the interface), or use a refactoring tool (gopls, rf) for moves and renames"+hint)), true
	}
	return final(Denied("breaks-passing-test", "this edit breaks "+names+", which passed before it: if intended, change "+names+" first so it expects the new behaviour")), true
}

// testEdit: the result after the edit first, the one before only for green.
// A check that ran on that green result comes ahead of both.
func testEdit(before, after State) Outcome {
	switch {
	case after.Added.Verdict != "":
		return final(after.Added)
	case after.Refactor.Verdict == "allow" && after.Result == lang.Red: // a removal step that leaves tests red (#1028, #1340)
		return final(Allowed("red", after))
	case after.Refactor.Cause == "refactor" && after.AddsTests: // allowed: what do the added tests detect? (Q58)
		return Outcome{Next: AddedCheck}
	case after.Refactor.Verdict != "":
		return final(after.Refactor)
	}
	switch after.Result {
	case 0:
		return Outcome{Next: RunAfter}
	case lang.Red:
		switch after.Weakened.Verdict { // first: a lost mutant denies whatever else the edit is (Q71)
		case "":
			return Outcome{Next: WeakenedCheck}
		case "deny":
			return final(after.Weakened)
		}
		if after.RemovalTests { // a removal's step: against the last green too (#1028)
			return Outcome{Next: RemovalStep}
		}
		// A test outside the dirty ones that fails after the edit and passed
		// before it is broken, as by a production edit (Q67, #755). Without
		// the dirty run's units, no test is known to be another's.
		if after.Dirty != nil {
			others := State{Units: maps.Clone(after.Units)}
			maps.DeleteFunc(others.Units, func(u lang.UnitID, _ bool) bool { return after.Dirty[u] })
			if o, ok := breaksPassing(before, others); ok {
				return o
			}
		}
		return final(Allowed("red", after))
	case lang.Amber:
		if noRed(after.Cause) {
			return final(Denied("amber/"+after.Cause, "after this test edit no test can say red: keep a test able to fail on an assertion"))
		}
		return final(Allowed("amber", after)) // broken code: a test may call code that does not exist yet (ADR 0009)
	}
	if after.RemovalTests { // the end of a removal: against the last green, so the result before is not asked for (#1001, #1028)
		return Outcome{Next: RemovalStep}
	}
	switch before.Result {
	case 0:
		return Outcome{Next: RunBefore}
	case lang.Green:
		return Outcome{Next: TestRefactorCheck}
	}
	if after.ProdAtLastGreen { // production is the last green's: judge the test edit against it, not the broken tree (#1104)
		return Outcome{Next: TestLastGreen}
	}
	if after.TestsBackToLastGreen { // the tests are the last green's again: the cycle's production faces the cycle-end gates (#1147)
		return Outcome{Next: OverImplementedGate}
	}
	if after.OwnTests != nil { // the cycle's own tests: their red step is shown at the last green (#1403)
		return Outcome{Next: OwnTestsAtLastGreen}
	}
	return final(Denied("test-passes", "test passes without new code: a new or changed test must fail on an assertion first"+failedBefore(before)+changedHint(after)))
}

// OwnTestsFailed judges a test edit whose touched tests are this cycle's
// (#1403): each must have failed before the edit and must fail at the last
// green's production, on an assertion or as broken code there (ADR 0009);
// then the cycle's production faces the over-implemented gate. Broken code
// counts only for a single touched test beside no other test changed since
// the last green (OtherTestsChanged): else it may be another's (#1533).
func OwnTestsFailed(names []string, before, atLastGreen State) Outcome {
	for _, s := range []State{before, atLastGreen} {
		if (s.OtherTestsChanged || len(names) > 1) && (s.Cause == "compile-error" || s.Cause == "panic") {
			return final(Denied("test-passes", "test passes without new code: a new or changed test must fail on an assertion first; "+strings.Join(names, ", ")+" ran into broken code before this edit or at the last green, and another test changed since the last green, or one of several touched at once, may have broken it, so the failure can't be told theirs (#1533): take the tests back to the last green (Q117), or change one test at a time"+changedHint(atLastGreen)))
		}
	}
	if !namedFailed(names, before) || !namedFailed(names, atLastGreen) {
		return final(Denied("test-passes", "test passes without new code: a new or changed test must fail on an assertion first; "+strings.Join(names, ", ")+" must fail before this edit and at the last green"+changedHint(atLastGreen)))
	}
	return Outcome{Next: OverImplementedGate}
}

// namedFailed: each named test ran in s and none of its units passed, or s
// is broken code (amber compile-error or panic).
func namedFailed(names []string, s State) bool {
	if s.Result == lang.Amber {
		return s.Cause == "compile-error" || s.Cause == "panic"
	}
	for _, name := range names {
		ran := false
		for u, passed := range s.Units {
			if lang.TopTest(u[1]) != name {
				continue
			}
			if passed {
				return false
			}
			ran = true
		}
		if !ran {
			return false
		}
	}
	return true
}

// failedBefore names, for a reason, the units that failed before an edit
// (#802): tests by name, as breaksPassing does, and a package whose tests
// did not build as such; "" if none is known.
func failedBefore(before State) string {
	var names []string
	for u, passed := range before.Units {
		switch {
		case passed:
		case u[1] == "":
			names = append(names, u[0]+" (does not build)")
		default:
			names = append(names, u[1])
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	return "; before the edit these failed: " + strings.Join(names, ", ")
}

// RerunBefore are the units that failed after the edit with no result
// before it, in package and test order: RunBeforeFailed runs them on the
// tree before (Q67).
func RerunBefore(before, after State) []lang.Unit {
	var runs []lang.Unit
	for _, u := range slices.SortedFunc(maps.Keys(after.Units), func(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }) {
		if _, ok := before.Units[u]; !ok && !after.Units[u] {
			runs = append(runs, lang.Unit{Package: u[0], Test: u[1]})
		}
	}
	return runs
}

// Reran is before with every result of the rerun of the units RerunBefore
// names (a package reruns whole, #246); one of them without a result there
// did not pass.
func Reran(before, after State, results map[lang.UnitID]bool) State {
	units := map[lang.UnitID]bool{}
	maps.Copy(units, before.Units)
	maps.Copy(units, results)
	for _, u := range RerunBefore(before, after) {
		units[lang.UnitID{u.Package, u.Test}] = results[lang.UnitID{u.Package, u.Test}]
	}
	before.Units = units
	return before
}

// ReranReached is Reran for a rerun that stopped at the first passing
// package (#418): a rerun package it never reached, one with no result
// there, keeps no result before.
func ReranReached(before, after State, results map[lang.UnitID]bool) State {
	reached := map[string]bool{}
	for u := range results {
		reached[u[0]] = true
	}
	units := map[lang.UnitID]bool{}
	maps.Copy(units, before.Units)
	maps.Copy(units, results)
	for _, u := range RerunBefore(before, after) {
		if u.Test != "" || reached[u.Package] {
			units[lang.UnitID{u.Package, u.Test}] = results[lang.UnitID{u.Package, u.Test}]
		}
	}
	before.Units = units
	return before
}

// Run is one test run of a check, in the order they ran. Final: no later
// run changes the result (the dirty tests red, Q59; a failed build, #197).
type Run struct {
	Result lang.Result
	Cause  string
	Final  bool
}

// Settle is the result of runs: the first final run's, else the last one's.
func Settle(runs []Run) (lang.Result, string) {
	for _, r := range runs {
		if r.Final {
			return r.Result, r.Cause
		}
	}
	last := runs[len(runs)-1]
	return last.Result, last.Cause
}

func final(v Verdict) Outcome { return Outcome{Verdict: v} }

// noRed: amber in which no test can say red (no tests, or they hang), so
// production edits may not pass through it (#76).
func noRed(cause string) bool { return cause == "zero-tests" || cause == "timeout" }
