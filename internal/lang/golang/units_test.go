package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A top-level unit has no data sets (else it would be them), so deeper
// levels of -run cannot cut anything from it: only data sets set the depth.
func TestUnitsCommandRun(t *testing.T) {
	for _, c := range []struct {
		name  string
		tests []string
		want  string
	}{
		{"top-level", []string{"TestB", "TestA"}, "^(TestA|TestB)$"},
		{"data sets", []string{"TestCorpus/go/b", "TestCorpus/go/a"}, "^(TestCorpus)$/^(go)$/^(a|b)$"},
		{"top-level and data sets", []string{"TestA", "TestCorpus/go/a"}, "^(TestA|TestCorpus)$/^(go)$/^(a)$"},
		{"data sets of two depths", []string{"TestX/a", "TestCorpus/go/a"}, "^(TestCorpus|TestX)$/^(a|go)$"},
		{"quoted", []string{"TestX/a.b"}, `^(TestX)$/^(a\.b)$`},
	} {
		t.Run(c.name, func(t *testing.T) {
			var units []lang.Unit
			for _, name := range c.tests {
				units = append(units, lang.Unit{Package: "p", Test: name})
			}
			argv := Go{}.UnitsCommand("1m", units)
			i := slices.Index(argv, "-run")
			if i < 0 || argv[i+1] != c.want {
				t.Errorf("argv %q, want -run %q", argv, c.want)
			}
		})
	}
}
