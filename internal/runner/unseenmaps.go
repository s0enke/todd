package runner

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// unseenMaps is plainMaps for a tree that todd has not run: the adapter's
// command for such a tree also tells of a package that no asked unit needs
// and that does not build (#2059).
type unseenMaps struct {
	plainMaps
	b lang.UnseenBuilder
}

func (u unseenMaps) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	werr, timedOut, err, cov, perr := coverageOf(u.dir, u.b.UnitsOfUnseen(u.c.TestTimeout, once(only)), u.c, u.l)
	return answerOf(werr, err, perr, timedOut, only, cov)
}
