package mutation

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// cheapestFirst are the test packages of groups in the order of their cost,
// the cheapest first (#238): the sum of the CPU times of the units that
// unitsOf gives for a package. Equal costs go by name.
func cheapestFirst(groups map[string][]int, unitsOf func(dir string) []lang.Unit) []string {
	cost := map[string]time.Duration{}
	for dir := range groups {
		for _, u := range unitsOf(dir) {
			cost[dir] += u.CPU
		}
	}
	dirs := slices.Sorted(maps.Keys(groups))
	slices.SortStableFunc(dirs, func(a, b string) int { return cmp.Compare(cost[a], cost[b]) })
	return dirs
}
