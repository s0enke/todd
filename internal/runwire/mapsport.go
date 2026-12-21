package runwire

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/testrun/plain"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/vcs"
)

// Maps is the coverage map port as todd wires it (#1597): the caching
// adapter over the one that stores each run's passes over the plain run.
func Maps(vcs vcs.VCS, l lang.Language, c runner.Config) testrun.Maps {
	return wiredMaps{vcs, l, c}
}

type wiredMaps struct {
	vcs vcs.VCS
	l   lang.Language
	c   runner.Config
}

func (w wiredMaps) Map(q testrun.MapQ) testrun.MapA {
	cp := &plain.Copies{VCS: w.vcs, L: w.l}
	defer cp.Remove()
	return cached.Maps{
		Inner: plain.PassesStored{Inner: plain.PlainMaps{L: w.l, C: w.c, Copies: cp}, VCS: w.vcs, C: w.c},
		Kept:  cached.Files{},
		Scan: func(t testrun.Tree) (cached.Scanned, string) {
			dir, problem := cp.Of(t)
			if problem != "" {
				return cached.Scanned{}, problem
			}
			now, err := staleness.Scan(w.vcs, dir, w.l)
			if err != nil {
				return cached.Scanned{}, "todd could not read the shadow copy (" + err.Error() + ")"
			}
			now.Toolchain = runner.MapToolchain(w.l, w.c, t.Root) // another toolchain's map is stale (#967)
			return cached.Scanned{Now: now, Dir: dir, Standing: runner.Standing(w.vcs, w.l, w.c, t.Root, t.Files), Conversions: runner.Conversions(w.vcs, w.l, w.c, t.Root, t.Files)}, ""
		},
		Log: w.c.LogLine,
	}.Map(q)
}

// Kept is the port to the kept maps as todd wires it (#1597): in files.
func Kept() testrun.KeptMaps { return cached.Files{} }
