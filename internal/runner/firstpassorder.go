package runner

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// FirstPassOrder splits a rerun's units: first are its whole-package units
// with tests in cov, to run one at a time until one passes (#418), the
// fastest first by their tests' time in cov and a package with an untimed
// test last; plain are the rest, never nil (nil runs every test).
func FirstPassOrder(units []lang.Unit, cov lang.CoverageMap) (plain, first []lang.Unit) {
	sum, untimed := map[string]time.Duration{}, map[string]bool{}
	mapped := map[string]bool{}
	for _, t := range cov.Units {
		sum[t.Package] += t.Elapsed
		untimed[t.Package] = untimed[t.Package] || t.Elapsed == 0
		mapped[t.Package] = true
	}
	plain = []lang.Unit{}
	for _, u := range units {
		if u.Test == "" && mapped[u.Package] {
			first = append(first, u)
		} else {
			plain = append(plain, u)
		}
	}
	took := func(u lang.Unit) time.Duration {
		if untimed[u.Package] {
			return math.MaxInt64
		}
		return sum[u.Package]
	}
	slices.SortStableFunc(first, func(a, b lang.Unit) int { return cmp.Compare(took(a), took(b)) })
	return plain, first
}
