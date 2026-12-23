export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Hand: the seam inside package runner. CoverageRun becomes the wiring; the
# rules get the real run as an interface (MapRuns); realMaps is the real side.
python3 - <<'PY'
import re
p='internal/runner/run.go'
s=open(p).read()
a=s.index('func CoverageRun(')
b=s.index('func CoverageUnits(')
head=s[a:s.index('\n',a)+1]
s=s[:a]+head+'\treturn coverageRun(realMaps{vcs, l, c, root, files}, root, units, all)\n}\n\n'+s[b:]
open(p,'w').write(s)
PY
cat > internal/runner/maprules.go <<'GO'
package runner

import (
	"fmt"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// MapRuns is what the map rules ask of the real coverage run (#1597).
type MapRuns interface {
	// Shadow is a shadow copy of the tree and its scan; done removes it.
	Shadow() (dir string, now covcache.Tree, done func(), problem string)
	// Standing and Conversions are the language's answers for StaleWith.
	Standing() func([]lang.Line) (map[lang.Line]lang.Stand, error)
	Conversions() func([]lang.Line) ([]lang.Line, error)
	// Units runs only, every unit if nil, with coverage in dir.
	Units(dir string, only []lang.Unit) (cov lang.CoverageMap, timedOut bool, err error)
	// Passed stores a run's passes: they are the tree's too (Q98).
	Passed(passed map[lang.UnitID]bool)
	LogLine(msg string, args ...any)
}

// coverageRun is the map rules over a real coverage run: the nearest kept
// map, its stale units, the merge and the save. The map is cached (#145):
// only the units the changes since the cached map may affect run again.
func coverageRun(real MapRuns, root string, units []lang.Unit, all bool) (m lang.CoverageMap, ran []lang.Unit, timedOut bool, problem string) {
	start := time.Now()
	shadow, now, done, problem := real.Shadow()
	if problem != "" {
		return lang.CoverageMap{}, nil, false, problem
	}
	defer done()
	cached, _ := covcache.Nearest(root, now)   // none yet: StaleThrough says every unit
	only := append([]lang.Unit(nil), units...) // never the caller's array
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	if !all {
		stale, by, every := covcache.StaleWith(cached, now, shadow, real.Standing(), real.Conversions()) // an unseen file through standing lines (#920)
		all = every
		only = append(only, stale...)
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "by_decl", "by_conv", "whole_pkgs"} {
			if by[k] > 0 {
				causes = append(causes, k, by[k])
			}
		}
	}
	if !all && len(only) == 0 {
		m := covcache.Moved(cached.Map, cached.Tree, now)
		_ = covcache.Save(root, covcache.Cache{Tree: now, Map: m}) // the map of now: of HEAD if clean (#194)
		return m, nil, false, ""
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	cov, timedOut, err := real.Units(shadow, only)
	if err != nil || timedOut {
		problem = "todd could not build the coverage map (" + fmt.Sprint(err) + ")"
		real.LogLine("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", timedOut, "problem", problem}, causes...)...)
		return lang.CoverageMap{}, nil, timedOut, problem
	}
	ran = cov.Units
	passed := map[lang.UnitID]bool{}
	for _, u := range ran {
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	real.Passed(passed) // a pass is the tree's too (Q98); a failure may be a panic, which a units run tells
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		cov = covcache.Merge(covcache.Moved(covcache.Forget(cached.Map, only), cached.Tree, now), cov, whole...) // a data set gone leaves the map (#227)
	}
	_ = covcache.Save(root, covcache.Cache{Tree: now, Map: cov}) // no cache: the next map is built in full
	real.LogLine("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(ran), "total", len(cov.Units), "timed_out", false}, causes...)...)
	return cov, ran, false, ""
}
GO
cat > internal/runner/mapreal.go <<'GO'
package runner

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// realMaps is the real coverage run of one tree: root with files set.
type realMaps struct {
	vcs   vcs.VCS
	l     lang.Language
	c     Config
	root  string
	files map[string]string
}

func (r realMaps) Shadow() (string, covcache.Tree, func(), string) {
	shadow, problem := ShadowWith(r.vcs, r.root, r.files, VendorOf(r.l)...)
	if problem != "" {
		return "", covcache.Tree{}, nil, problem
	}
	done := func() { _ = os.RemoveAll(shadow) }
	now, err := covcache.Scan(r.vcs, shadow, r.l)
	if err != nil {
		done()
		return "", covcache.Tree{}, nil, "todd could not read the shadow copy (" + err.Error() + ")"
	}
	now.Toolchain = MapToolchain(r.l, r.c, r.root) // another toolchain's map is stale (#967)
	return shadow, now, done, ""
}

func (r realMaps) Standing() func([]lang.Line) (map[lang.Line]lang.Stand, error) {
	return Standing(r.vcs, r.l, r.c, r.root, r.files)
}

func (r realMaps) Conversions() func([]lang.Line) ([]lang.Line, error) {
	return Conversions(r.vcs, r.l, r.c, r.root, r.files)
}

func (r realMaps) Units(dir string, only []lang.Unit) (lang.CoverageMap, bool, error) {
	werr, timedOut, err, cov, perr := CoverageUnits(r.l, r.c, only, dir)
	return cov, timedOut, errors.Join(werr, err, perr)
}

func (r realMaps) Passed(passed map[lang.UnitID]bool) {
	putResults(r.vcs, r.c, r.files, passed, "")
}

func (r realMaps) LogLine(msg string, args ...any) { r.c.LogLine(msg, args...) }
GO
