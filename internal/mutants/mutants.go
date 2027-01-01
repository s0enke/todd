// Package mutants answers the mutant questions of a check (GLOSSARY.md). It
// alone runs mutants for a check.
package mutants

import (
	"github.com/s0enke/todd/internal/added"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/weakened"
)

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

func (m *Mutants) asks(q mode.Question) bool {
	if m.mode.Asks(q) {
		return true
	}
	m.notAsked = append(m.notAsked, q)
	return false
}

// NotAsked are the questions that the check came to and the mode did not ask,
// on whatever route.
func (m *Mutants) NotAsked() []mode.Question { return m.notAsked }

// NewDetections asks which mutants only the tests that the edit adds detect.
func (m *Mutants) NewDetections() judge.NewAnswer {
	if !m.asks(mode.New) {
		return judge.NewNotAsked
	}
	return judge.NewOf(added.Of(m.broker, m.vcs, m.lang, m.config, m.root, m.file, m.text))
}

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

// Undetected asks which mutants of the changed lines no test detects.
func (m *Mutants) Undetected(c Change) judge.UndetectedAnswer {
	if !m.asks(mode.Undetected) {
		return judge.UndetectedNotAsked
	}
	// Where the adapter has a diff mode, it mutates only the changed lines,
	// not the functions holding them (#361, ADR 0010).
	dl, mutated := cycle.Diffing(m.vcs, m.lang, m.root, c.Since, c.Files)
	mutated[m.file] = m.text
	sel := mutation.BoundSelection(m.broker.For(m.vcs, m.lang, m.config), dl, m.config, m.root, c.Tree, mutation.SelectionFacts{File: m.file, Content: m.text})
	return judge.UndetectedOf(mutation.SurvivorsBy(m.broker, m.vcs, m.lang, sel, m.config, m.root, c.Tree, mutated, c.Scope.Packages, c.Scope.Changed))
}

// Change is the production change that faces the cycle-end gate (Q57).
type Change struct {
	Since cycle.Base        // it is the change since this base
	Files map[string]string // its files, with their content
	Tree  map[string]string // Files and the edited file
	Scope cycle.Scope
}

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

// For answers the questions about the edit of file to text.
func For(broker runner.MapsBroker, kept testrun.KeptMaps, v vcs.VCS, l lang.Language, c runner.Config, root, file, text string) *Mutants {
	return &Mutants{mode: c.Mutants, broker: broker, kept: kept, vcs: v, lang: l, config: c, root: root, file: file, text: text}
}
