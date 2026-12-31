package plain

import (
	"errors"
	"fmt"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs"
)

// Maps is the coverage run with nothing kept: each unit asked for runs
// alone with coverage in dir, a shadow copy of the tree. dir already is the
// question's root with its files set (mapIn's caller makes it), so Units
// reads neither.
type Maps struct {
	L   lang.Language
	C   runner.Config
	Dir string
}

func (p Maps) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	werr, timedOut, err, cov, perr := runner.CoverageUnits(p.L, p.C, only, p.Dir)
	return answerOf(werr, err, perr, timedOut, only, cov)
}

// answerOf is the port's answer of a coverage run that was asked for only.
func answerOf(werr error, err error, perr error, timedOut bool, only []lang.Unit, cov lang.CoverageMap) testrun.MapA {
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		cause := ""
		switch {
		case errors.Is(err, runner.ErrAtDeadline): // no fact about the tree
		case timedOut && only != nil && len(only) == 0: // nor this: no test ran (#2065)
		case timedOut:
			cause = "timeout"
		case errors.Is(perr, lang.ErrNoBuild):
			cause = "compile-error"
		}
		return testrun.MapA{TimedOut: timedOut, Problem: "todd could not build the coverage map (" + fmt.Sprint(err) + ")", Cause: cause}
	}
	return testrun.MapA{Map: cov, Ran: cov.Units}
}

// PassesStored is inner with the passes of each run stored: a pass is the
// tree's too (Q98); a failure may be a panic, which a units run tells.
type PassesStored struct {
	Inner cached.Runs
	VCS   vcs.VCS
	C     runner.Config
}

func (p PassesStored) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	a := p.Inner.Units(root, files, only)
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran { // none if a has a problem
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	runner.CacheOf(p.VCS, p.C).Put(testrun.UnitsQ{Root: root, Files: files}, testrun.UnitsA{Results: passed})
	return a
}
