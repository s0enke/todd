package check

import (
	"maps"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// listedOnce is a record whose ChangedBy was listed once, so the facts a
// check reads off it share one git listing and one hash pass.
type listedOnce struct {
	base.Record
	changed []string
}

func (r listedOnce) ChangedBy(vcs.VCS, string) []string { return r.changed }

// sinceLastGreen is after, the state after a production edit, with what
// changed in the project at root since the last green.
func sinceLastGreen(vcs vcs.VCS, l lang.Language, c runner.Config, root string, after judge.State) judge.State {
	if r, ok := base.Load(root); ok { // a production edit: the test files on disk are the tree's after it
		after.ChangedSinceLastGreen = r.ChangedBy(vcs, root) // named on a deny that reads the last green (#1247)
		after.UpstreamMoved = upstreamMoved(vcs, c, root, r) // named beside them (#1254)
		after.TestsAtLastGreen = base.TestsSame(vcs, l, listedOnce{r, after.ChangedSinceLastGreen}, root)
	}
	return after
}

// prodGate is the cycle-end gate (Q57) after the production edit of file to
// content. green: the edit is a refactor against the last green.
func prodGate(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, green bool) judge.Verdict {
	// Every production file changed since the last green (Q86), not only
	// this one: the others may have changed while the tests stayed red (#134).
	v := gateOf(broker, vcs, l, c, root, file, content, cycle.ChangedProduction(vcs, l, root, base.For(vcs, l, root, c), file, content), green)
	// Its allow moves the record once the test files changed since the last
	// green are judged too (#1579); a test edit judged them before its gate.
	// Mutants judge them, so nothing does with mutants off (#2260).
	if v.Verdict == "allow" && !c.MutantsOff {
		if w := refactor.ChangedTestsSince(broker, kept, vcs, l, c, root, file, content); w.Verdict != "allow" {
			return w
		}
	}
	return base.Recorded(kept, vcs, l, c, root, file, content, sure(vcs, v))
}

// gate is gateOf, whose allow moves the record.
func gate(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, file string, content string, files map[string]string, green bool) judge.Verdict {
	return base.Recorded(kept, vcs, l, c, root, file, content, gateOf(broker, vcs, l, c, root, file, content, files, green))
}

// gateOf is the cycle-end gate (Q57) on files, the production changed since
// the last green, after the edit of file to content: every changed line
// runs, and no mutant of it survives (with mutants off, #2260, none runs).
// green: the tests passed before, a refactor.
func gateOf(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, files map[string]string, green bool) judge.Verdict {
	// The tests run with file set to content: a test edit's file is no
	// production file (#1147).
	tree := maps.Clone(files)
	tree[file] = content
	files, since, problem := gated(vcs, l, c, root, file, content, base.For(vcs, l, root, c), files)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	// Only the packages with changed lines are mutated (Q33, Q61), on those
	// lines only in diff mode (Q76).
	scope := cycle.ScopeOfFiles(vcs, l, root, since, files)
	// A changed statement no test runs needs no mutant to tell (#260); an
	// embedded file may run as a copy coverage cannot see.
	cov, problem := testrun.UnitsMap(broker.For(vcs, l, c), root, tree)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	unrun, problem := cycle.UnrunThrough(l, scope, cov, tree, runner.Standing(vcs, l, c, root, tree)) // a declaration too (#853)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if len(unrun) > 0 {
		return judge.Unrun(green, unrun)
	}
	var left []lang.Mutant
	if !c.MutantsOff {
		// Where the adapter has a diff mode, it mutates only the changed lines,
		// not the functions holding them (#361, ADR 0010).
		dl, mutated := cycle.Diffing(vcs, l, root, since, files)
		mutated[file] = content
		sel := mutation.BoundSelection(broker.For(vcs, l, c), dl, c, root, tree, mutation.SelectionFacts{File: file, Content: content})
		left, problem = mutation.SurvivorsBy(broker, vcs, l, sel, c, root, tree, mutated, scope.Packages, scope.Changed)
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
	}
	// The gate judged every production change since the last green: its
	// allow may move the record there.
	if green {
		return judge.Refactor(left)
	}
	return judge.OverImplemented(left)
}

// transition is judge.Transition for an edit of this kind, with the units
// RunBeforeFailed names rerun on the tree before (Q67); a problem there is
// a final todd-error.
func transition(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, kind lang.Kind, before, after judge.State) judge.Outcome {
	o, _ := transitionReran(kept, vcs, l, c, root, kind, before, after)
	return o
}

// transitionReran is transition, with before as it judged it: with the
// results of the rerun on the tree before, so a later transition need not
// run them again (#1132).
func transitionReran(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, kind lang.Kind, before, after judge.State) (judge.Outcome, judge.State) {
	o := judge.Transition(kind, before, after)
	if o.Next == judge.RunBeforeFailed {
		m, _ := base.Map(kept, l, c, root) // no map: no test of a package known, it runs
		stored := runner.Passes(vcs, c).Passes(testrun.PassesQ{Root: root, Units: judge.RerunBefore(before, after), Tests: m.Map.Units})
		results, rest := stored.Passed, stored.Rest
		if plain, first := runner.FirstPassOrder(rest, m.Map); first != nil {
			var reached judge.State
			var problem string
			o, reached, rest, problem = firstPass(vcs, l, c, root, kind, before, after, results, plain, first)
			if problem != "" {
				return judge.Outcome{Verdict: judge.Denied("todd-error", problem)}, before
			}
			if o.Next != judge.RunBeforeFailed {
				return o, reached
			}
		}
		if len(rest) > 0 { // none: an empty units run would still run
			_, ran, problem := runner.UnitsResult(vcs, l, c, root, nil, rest)
			if problem != "" {
				return judge.Outcome{Verdict: judge.Denied("todd-error", problem)}, before
			}
			maps.Copy(results, ran)
		}
		before = judge.Reran(before, after, results)
		o = judge.Transition(kind, before, after)
	}
	return o, before
}

// firstPass reruns plain on the tree before, then the packages of first
// one at a time until one passes (#418), into results, and transitions on
// what it reached. unreached are the packages of first it never reached;
// if the transition still needs them, they rerun plainly (the fallback). A
// metrics line says how many it reached and whether the transition still
// asks for a rerun; with none unreached, no fallback runs.
func firstPass(vcs vcs.VCS, l lang.Language, c runner.Config, root string, kind lang.Kind, before, after judge.State, results map[lang.UnitID]bool, plain, first []lang.Unit) (o judge.Outcome, reached judge.State, unreached []lang.Unit, problem string) {
	a := runner.UnitsRun(vcs, l, c, testrun.UnitsQ{Root: root, Units: plain, First: first})
	if a.Problem != "" {
		return o, before, nil, a.Problem
	}
	maps.Copy(results, a.Results)
	reached = judge.ReranReached(before, after, results)
	o = judge.Transition(kind, reached, after)
	for _, u := range first {
		if _, ok := reached.Units[lang.UnitID{u.Package, u.Test}]; !ok {
			unreached = append(unreached, u)
		}
	}
	c.Emit(domainevent.FirstPassRan{Packages: len(first), Reached: len(first) - len(unreached), Fallback: o.Next == judge.RunBeforeFailed})
	return o, reached, unreached, ""
}
