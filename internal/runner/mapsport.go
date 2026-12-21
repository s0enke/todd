package runner

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/vcs"
)

// Maps is the coverage map port as todd wires it (#1597): the caching
// adapter over the one that stores each run's passes over the plain run.
func Maps(vcs vcs.VCS, l lang.Language, c Config) runport.Maps {
	return wiredMaps{vcs, l, c}
}

// Kept is the port to the kept maps as todd wires it (#1597): in files.
func Kept() runport.KeptMaps { return cached.Files{} }

type wiredMaps struct {
	vcs vcs.VCS
	l   lang.Language
	c   Config
}

func (w wiredMaps) Map(q runport.MapQ) runport.MapA {
	cp := &Copies{VCS: w.vcs, L: w.l}
	defer cp.Remove()
	return cached.Maps{
		Inner: PassesStored{PlainMaps{w.l, w.c, cp}, w.vcs, w.c},
		Kept:  cached.Files{},
		Scan: func(t runport.Tree) (cached.Scanned, string) {
			dir, problem := cp.Of(t)
			if problem != "" {
				return cached.Scanned{}, problem
			}
			now, err := staleness.Scan(w.vcs, dir, w.l)
			if err != nil {
				return cached.Scanned{}, "todd could not read the shadow copy (" + err.Error() + ")"
			}
			now.Toolchain = MapToolchain(w.l, w.c, t.Root) // another toolchain's map is stale (#967)
			return cached.Scanned{Now: now, Dir: dir, Standing: Standing(w.vcs, w.l, w.c, t.Root, t.Files), Conversions: Conversions(w.vcs, w.l, w.c, t.Root, t.Files)}, ""
		},
		Log: w.c.LogLine,
	}.Map(q)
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
		s.dir, s.problem = ShadowWith(s.VCS, t.Root, t.Files, VendorOf(s.L)...)
		s.made = true
	}
	return s.dir, s.problem
}

func (s *Copies) Remove() {
	if s.dir != "" {
		_ = os.RemoveAll(s.dir)
	}
}

// PlainMaps is the coverage run with nothing kept: each unit asked runs
// alone with coverage in a shadow copy of the tree.
type PlainMaps struct {
	L      lang.Language
	C      Config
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
	werr, timedOut, err, cov, perr := CoverageUnits(p.L, p.C, only, dir)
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
	C     Config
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
	PutResults(p.VCS, p.C, q.Files, passed, "")
	return a
}
