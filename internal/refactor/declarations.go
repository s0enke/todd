package refactor

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// declarationsIn judges the declarations of dirs that a green test edit's
// tests reach only through the lines standing for them (#855, Q102), with
// todd's own runs: missed are those no passing test detects after the edit
// (none covers it: missed without a run, as in weakened; pass one first, by
// the map's packages, #1350), was those the
// edited tests detect before it, run alone (Q89). A step that fails leaves
// the rest with nothing to judge, and its problem.
func declarationsIn(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, dirs []string) (missed, was map[lang.Mutant]bool, problem string) {
	if runner.Standing(vcs, l, c, root, nil) == nil {
		return nil, nil, "" // no answer: no declaration to judge, no run
	}
	before, mapBefore := testrun.UnitsMap(broker.For(vcs, l, c), root, nil)
	pkg, tests := testedit.EditedTests(before, file, root, l, content)
	decls, listing := mutation.DeclarationMutants(vcs, l, c, root, before, dirs, pkg, tests)
	if len(decls) == 0 {
		return nil, nil, cmp.Or(mapBefore, listing) // none to judge: no map after (#911)
	}
	files := map[string]string{file: content}
	after, mapAfter := testrun.UnitsMap(broker.For(vcs, l, c), root, files)
	lines := make([]lang.Line, len(decls))
	for i, m := range decls {
		src, _ := os.ReadFile(filepath.Join(root, m.File)) // unreadable: it does not build either
		at := mutation.AtStatement(l, src, m)
		lines[i] = lang.Line{File: filepath.Clean(at.File), Line: at.Line}
	}
	covering, _, err := covermap.CoveringTests(after, lines, runner.Standing(vcs, l, c, root, files))
	var answer string
	if err != nil {
		answer = "todd could not tell which lines stand for the declarations the edited tests reach (" + err.Error() + ")"
	}
	missed, was = map[lang.Mutant]bool{}, map[lang.Mutant]bool{}
	start := time.Now()
	hit, settled, stored, caughtAfter := mutation.CaughtCounted(vcs, l, c, after.Packages, root, files, decls, func(m lang.Mutant) []lang.Unit {
		return covering[lines[slices.Index(decls, m)]] // none: no run, missed
	})
	c.Emit(domainevent.DeclarationsJudged{Mutants: len(decls), Settled: settled, Stored: stored, Runs: len(decls) - settled - stored, Took: time.Since(start)})
	for i, m := range decls[:len(hit)] { // none on a problem
		if !hit[i] {
			missed[m] = true
		}
	}
	edited := make([]lang.Unit, len(tests))
	for i, name := range tests {
		edited[i] = lang.Unit{Package: pkg, Test: name}
	}
	lost := slices.Collect(maps.Keys(missed))
	caught, caughtBefore := mutation.Confirming(vcs, l, c, root, nil)(lost, func(lang.Mutant) []lang.Unit { return edited })
	for i, m := range lost[:len(caught)] { // none on a problem
		was[m] = caught[i]
	}
	return missed, was, cmp.Or(mapBefore, listing, mapAfter, answer, caughtAfter, caughtBefore)
}
