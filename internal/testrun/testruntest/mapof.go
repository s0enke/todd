package testruntest

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// MapOf answers each question about a map with cov, whatever tree it is
// about, and without a problem (#2129).
func MapOf(cov lang.CoverageMap) *Maps {
	return &Maps{A: testrun.MapA{Map: cov}}
}
