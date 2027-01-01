package check

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/added"
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/weakened"
)

// checkTest applies a test change in a shadow copy and allows it if the
// tests there end red or amber from broken code (ADR 0009), or pass as a
// refactor step.
func checkTest(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	if r, ok := base.Load(root); ok && r.Restored(vcs, root, file, content) {
		return judge.Allow("code-unchanged") // the last green again: nothing to judge (#957)
	}
	refresh := func() {
		if cycle.CodeClean(vcs, l, root, c.Base) {
			_, _ = result.BeforeOf(kept, vcs, l, c, root, nil) // saves the map of HEAD for the edits after it (#259); not on amber (#621)
		} else {
			base.EnsureMap(kept, vcs, l, c, root) // as BeforeOf does (#1422)
		}
	}
	after, problem := result.StateThen(kept, vcs, l, c, root, map[string]string{file: content}, false, refresh)
	if problem != "" { // a red dirty run can come with a problem (#2201)
		return judge.Denied("todd-error", problem)
	}
	after.RemovalTests = endsRemoval(kept, vcs, l, c, root, file, content) // a step of a removal, red or its end (#1001, #1028)
	if r, ok := base.Load(root); ok {                                      // production is the tree's: a test edit does not touch it (#1104)
		after.ChangedSinceLastGreen = r.ChangedBy(vcs, root) // named on a deny that reads the last green (#1246)
		after.UpstreamMoved = upstreamMoved(vcs, c, root, r) // named beside them (#1254)
		after.ProdAtLastGreen = base.ProdSame(vcs, l, listedOnce{r, after.ChangedSinceLastGreen}, root)
		last, _ := r.File(vcs, root, file) // not there at the last green: none
		old, _ := os.ReadFile(filepath.Join(root, file))
		if after.Result == lang.Green && cycle.BackTo(l, last, old, []byte(content)) { // the cycle's own tests taken back (#1147); read only on green
			rebound, err := cycle.ReboundBeside(l, file, last, old, []byte(content), func() (was, is lang.Bindings, err error) {
				if was, err = runner.Bindings(kept, vcs, l, c, root, nil); err == nil {
					is, err = runner.Bindings(kept, vcs, l, c, root, map[string]string{file: content})
				}
				return was, is, err
			})
			if err != nil {
				return judge.Denied("todd-error", "todd could not read the bindings of the code ("+err.Error()+")") // Q168
			}
			after.TestsBackToLastGreen = !rebound
		}
		after.OwnTests, _ = cycle.OwnTouched(l, last, old, []byte(content)) // the cycle's own tests changed (#1403)
	}
	after.AddsTests = testedit.AddsTests(l, root, file, content)
	m := mutantsFor(broker, kept, vcs, l, c, root, file, content)
	v := testEditSteps(m, broker, kept, vcs, l, c, root, file, content, after).Unasked(c.Mutants, m.NotAsked()) // the hint says what todd did not ask (#2261)
	if after.RemovalTests { // its green end is a judged step, the last green's map moved through it and its read units run again (#1384)
		since := base.For(vcs, l, root, c)
		_, _ = base.MapInStep(kept, vcs, l, c, root, since) // with mutants off no judgement did it (#2261); a problem: the map stays behind
		if cov, p := base.LastGreenMap(kept, vcs, l, c, root, since); p == "" {
			return base.RemovalEndedRun(kept, vcs, l, c, root, file, content, v, cov, cycle.ChangedSince(vcs, l, root, since, lang.Production))
		}
	}
	return testEdited(broker, kept, vcs, l, c, root, file, content, v)
}

// testEditSteps asks the state machine for the next step of the test edit
// of file to content and runs it, until there is a verdict (#1337). after is
// the state after the edit, its facts included.
func testEditSteps(m *Mutants, broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.Verdict {
	o := transition(kept, vcs, l, c, root, lang.Test, judge.State{}, after)
	for {
		//exhaustive:enforce
		switch o.Next { // no default: make lint fails on a step that is not named here (#1343)
		case judge.Final:
			return o.Verdict
		case judge.WeakenedCheck:
			after.Weakened = judge.OfWeakened(m.LostDetections(TouchedTests, after))
			o = transition(kept, vcs, l, c, root, lang.Test, judge.State{}, after)
		case judge.AddedCheck:
			after.Added = judge.OfNew(m.NewDetections(), after.Refactor)
			o = transition(kept, vcs, l, c, root, lang.Test, judge.State{}, after)
		case judge.RunBefore:
			before, cause, problem := before.BeforeResult(kept, vcs, l, c, root, filepath.Dir(file))
			if problem != "" {
				return judge.Denied("todd-error", problem)
			}
			o = transition(kept, vcs, l, c, root, lang.Test, judge.State{Result: before, Cause: cause}, after)
		case judge.OwnTestsAtLastGreen: // a verdict, or the cycle-end gate is next (#1403)
			o = before.OwnTestsFailed(vcs, l, c, root, file, content, after.OwnTests)
		case judge.RemovalStep:
			after.Refactor = judge.OfLost(m.LostDetections(LastGreen, after))
			o = transition(kept, vcs, l, c, root, lang.Test, judge.State{}, after)
		case judge.TestLastGreen:
			after.Refactor = judge.OfLost(m.LostDetections(LastGreen, after))
			o = transition(kept, vcs, l, c, root, lang.Test, judge.State{}, after)
		case judge.OverImplementedGate:
			// The tests changed since the last green are judged first (#1187).
			if v := judge.OfLost(m.LostDetections(ChangedSince, after)); v.Verdict != "allow" {
				return v
			}
			return gate(broker, kept, vcs, l, c, root, file, content, cycle.ChangedSince(vcs, l, root, base.For(vcs, l, root, c), lang.Production), false)
		case judge.TestRefactorCheck,
			// These never come here: the caller ran the tests after the edit,
			// transition does the rerun, and the last is of a production edit.
			judge.RunAfter, judge.RunBeforeFailed, judge.RefactorCheck:
			after.Refactor = judge.OfLost(m.LostDetections(TreeBefore, after))
			o = transition(kept, vcs, l, c, root, lang.Test, judge.State{}, after)
		}
	}
}

// Mutants answers the mutant questions about one edit of a project
// (GLOSSARY.md). It decides by the mode whether a question is asked, before
// it prepares anything. It answers with facts; judge makes the verdict.
type Mutants struct {
	mode       mode.Mode
	notAsked   []mode.Question
	broker     runner.MapsBroker
	kept       testrun.KeptMaps
	vcs        vcs.VCS
	lang       lang.Language
	config     runner.Config
	root       string
	file, text string // the edit: file gets the content text
}

// mutantsFor answers the questions about the edit of file to text.
func mutantsFor(broker runner.MapsBroker, kept testrun.KeptMaps, v vcs.VCS, l lang.Language, c runner.Config, root, file, text string) *Mutants {
	return &Mutants{mode: c.Mutants, broker: broker, kept: kept, vcs: v, lang: l, config: c, root: root, file: file, text: text}
}

func (m *Mutants) asks(q mode.Question) bool {
	if m.mode.Asks(q) {
		return true
	}
	m.notAsked = append(m.notAsked, q)
	return false
}

// NewDetections asks which mutants only the tests that the edit adds detect.
func (m *Mutants) NewDetections() judge.NewAnswer {
	if !m.asks(mode.New) {
		return judge.NewNotAsked
	}
	return judge.NewOf(added.Of(m.broker, m.vcs, m.lang, m.config, m.root, m.file, m.text))
}

// NotAsked are the questions that the check came to and the mode did not ask,
// on whatever route.
func (m *Mutants) NotAsked() []mode.Question { return m.notAsked }

// Against names what a test edit is compared with.
type Against string

// TouchedTests: what the tests that a red edit touches detected before it (Q71).
const TouchedTests Against = "touched tests"

// TreeBefore: the tree before a green edit (Q56).
const TreeBefore Against = "tree before"

// LastGreen: the last green, by the units that pass after the edit (#1026, #1104).
const LastGreen Against = "last green"

// ChangedSince: the last green, for each test changed since then (#1187).
const ChangedSince Against = "changed since"

// BeforeMove is ChangedSince right before the last green moves (#1579).
const BeforeMove Against = "before the move"

// LostDetections asks which mutants were detected before the edit and are not
// after it. after is the state of the tests after the edit.
func (m *Mutants) LostDetections(against Against, after judge.State) judge.LostAnswer {
	if !m.asks(mode.Lost) {
		return judge.LostNotAsked
	}
	switch against {
	case TreeBefore:
		return refactor.LostByGreenEdit(m.broker, m.vcs, m.lang, m.config, m.root, m.file, m.text)
	case LastGreen:
		return refactor.LostSinceLastGreen(m.broker, m.kept, m.vcs, m.lang, m.config, m.root, m.file, m.text, after)
	case ChangedSince:
		return refactor.LostByChangedTests(m.broker, m.kept, m.vcs, m.lang, m.config, m.root, m.file, m.text)
	case BeforeMove:
		return refactor.LostBeforeMove(m.broker, m.kept, m.vcs, m.lang, m.config, m.root, m.file, m.text)
	}
	touched, candidates, lost, problem := weakened.OfLost(m.broker, m.kept, m.vcs, m.lang, m.config, m.root, m.file, m.text, after)
	if problem != "" {
		return judge.LostUnknown(problem)
	}
	return judge.LostAlone(candidates, lost).ByTests(touched)
}

// testEdited is base.TestEdited for v, a test edit's verdict, after the
// test files changed since the last green are judged when v moves the
// last green (#1579). Their deny stands in its place, and the last green
// stays.
func testEdited(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, v judge.Verdict) judge.Verdict {
	if base.TestEditMoves(vcs, l, root, file, content, v) {
		if w := (judge.OfLost(mutantsFor(broker, kept, vcs, l, c, root, file, content).LostDetections(BeforeMove, judge.State{}))); w.Verdict != "allow" {
			return w
		}
	}
	return base.TestEdited(vcs, l, c, root, file, content, v)
}

// upstreamMoved are the files upstream delivered when its base under the
// last green r moved, logged on a metrics line with both bases (#1254).
func upstreamMoved(vcs vcs.VCS, c runner.Config, root string, r base.Record) []string {
	now, files := r.UpstreamMoved(vcs, root)
	if len(files) > 0 {
		c.LogLine("last green upstream moved", "old", r.Base, "new", now, "files", files)
	}
	return files
}

// endsRemoval says whether the test edit of file to content only deletes
// inside the tests the removal since the last green broke (#1001): the
// production files changed since then and the last green's map tell
// which. With no removal since then it is no step of one (#1753).
func endsRemoval(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) bool {
	since := base.For(vcs, l, root, c) // the last green (Q86), else T0 (#560)
	ran, removal := ranRemovedSince(kept, vcs, l, c, root, since, cycle.ChangedSince(vcs, l, root, since, lang.Production))
	if !removal {
		return false
	}
	broken := map[string]bool{}
	for u := range ran {
		broken[lang.TopTest(u[1])] = true // a subtest breaks its top-level test (#1279)
	}
	old, _ := os.ReadFile(filepath.Join(root, file))
	return removalTests(l, broken, old, []byte(content))
}

// ranRemovedSince is ranRemoved for the production files now (path ->
// content) changed since the last green since: the units that ran a line
// the removal since then deleted, if all of it deletes (#1003).
func ranRemovedSince(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, since cycle.Base, now map[string]string) (map[lang.UnitID]bool, bool) {
	was := map[string]string{}
	for f := range now {
		b, _ := since.File(vcs, root, f) // a new file: none
		was[f] = string(b)
	}
	m, _ := base.Map(kept, l, c, root)
	return ranRemoved(l, m, was, now)
}
