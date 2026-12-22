package mutation

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// FullPlans plan each of mutants against cov's covering tests of its
// statement's line, through the lines standing for it (Q102, #920), with
// no killer's hint: the units that would meet it.
func FullPlans(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, cov lang.CoverageMap) ([]covcache.Plan, string) {
	_, fulls, _, problem := plansOf(vcs, l, c, root, files, mutants, func(int) lang.CoverageMap { return cov }, nil)
	return fulls, problem
}

// plansOf plans each of mutants against the covering tests of its
// statement's line (Q102, #852), with killers' hint and without (fulls);
// dropped: nothing uses its line, so it neither runs nor survives. A
// mutant's file is read from files, or under root when the edit did not
// change it, as applied reads it (#1094).
func plansOf(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mutants []lang.Mutant, covOf func(int) lang.CoverageMap, killers map[string]lang.UnitID) (plans, fulls []covcache.Plan, dropped []bool, problem string) {
	ats := make([]lang.Mutant, len(mutants))
	lines := make([]lang.Line, len(mutants))
	for i, m := range mutants {
		src := sourceOf(files, m, root)
		ats[i] = AtStatement(l, []byte(src), m)
		lines[i] = lang.Line{File: ats[i].File, Line: ats[i].Line}
	}
	standing := askedOnce(runner.Standing(vcs, l, c, root, files), lines)
	plans, fulls, dropped = make([]covcache.Plan, len(mutants)), make([]covcache.Plan, len(mutants)), make([]bool, len(mutants))
	for i, m := range mutants {
		covering, ignored, err := covcache.CoveringTests(covOf(i), lines[i:i+1], standing)
		if err != nil {
			return nil, nil, nil, "todd could not tell which lines stand for " + m.File + " (" + err.Error() + ")"
		}
		dropped[i] = ignored[lines[i]]
		plans[i], fulls[i] = covcache.PlanAgainst(covering[lines[i]], killers[m.ID]), covcache.PlanAgainst(covering[lines[i]], lang.UnitID{})
	}
	return plans, fulls, dropped, ""
}

// sourceOf is the source of m's file from files, or read under root when the
// edit did not change it.
func sourceOf(files map[string]string, m lang.Mutant, root string) string {
	src, ok := files[filepath.Clean(m.File)]
	if !ok {
		b, _ := os.ReadFile(filepath.Join(root, m.File)) // unreadable: no statement lines, as an unparsed file
		src = string(b)
	}
	return src
}

// askedOnce is standing asked once, for all of lines, the first time a
// line needs it: a check pays for the answer only once, and only if some
// mutant's line has no covering unit of its own. Nil if standing is.
func askedOnce(standing func([]lang.Line) (map[lang.Line]lang.Stand, error), lines []lang.Line) func([]lang.Line) (map[lang.Line]lang.Stand, error) {
	if standing == nil {
		return nil
	}
	var answer map[lang.Line]lang.Stand
	var err error
	asked := false
	return func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		if !asked {
			answer, err = standing(lines)
			asked = true
		}
		return answer, err
	}
}
