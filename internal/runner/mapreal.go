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
