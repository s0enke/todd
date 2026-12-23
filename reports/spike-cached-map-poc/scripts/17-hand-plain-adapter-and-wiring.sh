export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/runner/mapsport.go <<'GO'
package runner

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/vcs"
)

// Maps is the coverage map port as todd wires it (#1597): the caching
// adapter over the one that stores each run's passes over the plain run.
func Maps(vcs vcs.VCS, l lang.Language, c Config) runport.Maps {
	return wiredMaps{vcs, l, c}
}

type wiredMaps struct {
	vcs vcs.VCS
	l   lang.Language
	c   Config
}

func (w wiredMaps) Map(q runport.MapQ) runport.MapA {
	cp := &copies{vcs: w.vcs, l: w.l}
	defer cp.remove()
	return cached.Maps{
		Inner: passesStored{plainMaps{w.l, w.c, cp}, w.vcs, w.c},
		Scan: func(t runport.Tree) (cached.Scanned, string) {
			dir, problem := cp.of(t)
			if problem != "" {
				return cached.Scanned{}, problem
			}
			now, err := covcache.Scan(w.vcs, dir, w.l)
			if err != nil {
				return cached.Scanned{}, "todd could not read the shadow copy (" + err.Error() + ")"
			}
			now.Toolchain = MapToolchain(w.l, w.c, t.Root) // another toolchain's map is stale (#967)
			return cached.Scanned{Now: now, Dir: dir, Standing: Standing(w.vcs, w.l, w.c, t.Root, t.Files), Conversions: Conversions(w.vcs, w.l, w.c, t.Root, t.Files)}, ""
		},
		Log: w.c.LogLine,
	}.Map(q)
}

// copies is the one shadow copy of a question's tree: the caching adapter
// scans it and the plain one runs in it.
type copies struct {
	vcs          vcs.VCS
	l            lang.Language
	made         bool
	dir, problem string
}

func (s *copies) of(t runport.Tree) (dir, problem string) {
	if !s.made {
		s.dir, s.problem = ShadowWith(s.vcs, t.Root, t.Files, VendorOf(s.l)...)
		s.made = true
	}
	return s.dir, s.problem
}

func (s *copies) remove() {
	if s.dir != "" {
		_ = os.RemoveAll(s.dir)
	}
}

// plainMaps is the coverage run with nothing kept: each unit asked runs
// alone with coverage in a shadow copy of the tree.
type plainMaps struct {
	l      lang.Language
	c      Config
	copies *copies
}

func (p plainMaps) Map(q runport.MapQ) runport.MapA {
	dir, problem := p.copies.of(q.Tree)
	if problem != "" {
		return runport.MapA{Problem: problem}
	}
	only := q.Only
	if only != nil && !q.All {
		only = append(slices.Clone(only), q.Also...)
	} else {
		only = nil
	}
	werr, timedOut, err, cov, perr := CoverageUnits(p.l, p.c, only, dir)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		return runport.MapA{TimedOut: timedOut, Problem: "todd could not build the coverage map (" + fmt.Sprint(err) + ")"}
	}
	return runport.MapA{Map: cov, Ran: cov.Units}
}

// passesStored is inner with the passes of each run stored: a pass is the
// tree's too (Q98); a failure may be a panic, which a units run tells.
type passesStored struct {
	inner runport.Maps
	vcs   vcs.VCS
	c     Config
}

func (p passesStored) Map(q runport.MapQ) runport.MapA {
	a := p.inner.Map(q)
	if a.Problem != "" {
		return a
	}
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran {
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	putResults(p.vcs, p.c, q.Files, passed, "")
	return a
}
GO
python3 - <<'PY'
p='internal/runner/run.go'; s=open(p).read()
old="	return cached.Map(realMaps{vcs, l, c, root, files}, root, units, all)\n"
new="	a := Maps(vcs, l, c).Map(runport.MapQ{Tree: runport.Tree{Root: root, Files: files}, Also: units, All: all})\n	return a.Map, a.Ran, a.TimedOut, a.Problem\n"
assert s.count(old)==1; s=s.replace(old,new)
old2='	"github.com/s0enke/todd/internal/runport/cached"\n'; assert s.count(old2)==1
s=s.replace(old2,'	"github.com/s0enke/todd/internal/runport"\n')
open(p,'w').write(s)
PY
