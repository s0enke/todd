package plain

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/vcs"
)

// PlainMaps is the coverage run with nothing kept: each unit asked runs
// alone with coverage in a shadow copy of the tree.
type PlainMaps struct {
	L      lang.Language
	C      runner.Config
	Copies *Copies
}

func (p PlainMaps) Map(q runport.MapQ) runport.MapA {
	dir, problem := p.Copies.Of(q.Tree)
	if problem != "" {
		return runport.MapA{Problem: problem}
	}
	only := q.Only
	if only != nil && !q.All {
		only = append(slices.Clone(only), q.Also...)
	} else {
		only = nil
	}
	werr, timedOut, err, cov, perr := runner.CoverageUnits(p.L, p.C, only, dir)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		return runport.MapA{TimedOut: timedOut, Problem: "todd could not build the coverage map (" + fmt.Sprint(err) + ")"}
	}
	return runport.MapA{Map: cov, Ran: cov.Units}
}

// PassesStored is inner with the passes of each run stored: a pass is the
// tree's too (Q98); a failure may be a panic, which a units run tells.
type PassesStored struct {
	Inner runport.Maps
	VCS   vcs.VCS
	C     runner.Config
}

func (p PassesStored) Map(q runport.MapQ) runport.MapA {
	a := p.Inner.Map(q)
	if a.Problem != "" {
		return a
	}
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran {
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	runner.PutResults(p.VCS, p.C, q.Files, passed, "")
	return a
}

// Copies is the one shadow copy of a question's tree: the caching adapter
// scans it and the plain one runs in it.
type Copies struct {
	VCS          vcs.VCS
	L            lang.Language
	made         bool
	dir, problem string
}

func (s *Copies) Of(t runport.Tree) (dir, problem string) {
	if !s.made {
		s.dir, s.problem = runner.ShadowWith(s.VCS, t.Root, t.Files, runner.VendorOf(s.L)...)
		s.made = true
	}
	return s.dir, s.problem
}

func (s *Copies) Remove() {
	if s.dir != "" {
		_ = os.RemoveAll(s.dir)
	}
}
