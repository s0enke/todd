package mutation

import (
	"slices"
	"testing"
)

// A package's functions split across at most n mutation runs (#754), as
// even as can be: each function in exactly one, none empty. The whole
// package (nil) is one run of nil.
func TestShardsOf(t *testing.T) {
	funcs := []string{"A", "B", "C", "D", "E"}
	for n := 1; n <= 7; n++ {
		got := shardsOf(funcs, n)

		seen := map[string]int{}
		for _, s := range got {
			if len(s) == 0 || len(s) > (len(funcs)+len(got)-1)/len(got) {
				t.Errorf("n=%d: shard %q of %q is empty or uneven", n, s, got)
			}
			for _, f := range s {
				seen[f]++
			}
		}
		if len(got) != min(n, len(funcs)) || len(seen) != len(funcs) || slices.ContainsFunc(funcs, func(f string) bool { return seen[f] != 1 }) {
			t.Errorf("n=%d: shards %q, want %d covering each of %q once", n, got, min(n, len(funcs)), funcs)
		}
	}
	if got := shardsOf(nil, 4); len(got) != 1 || got[0] != nil {
		t.Errorf("whole package: shards %q, want one of nil", got)
	}
}
