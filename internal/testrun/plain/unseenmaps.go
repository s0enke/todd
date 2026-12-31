package plain

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// UnseenMaps is plainMaps for a tree that todd has not run: the adapter's
// command for such a tree also tells of a package that no asked unit needs
// and that does not build (#2059).
type UnseenMaps struct {
	Maps
	B lang.UnseenBuilder
}

func (u UnseenMaps) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	werr, timedOut, err, cov, perr := runner.CoverageOf(u.Dir, u.B.UnitsOfUnseen(u.C.TestTimeout, runner.Once(only)), u.C, u.L)
	return answerOf(werr, err, perr, timedOut, only, cov)
}
