package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Go matches -run level by level, so one pattern for units of different
// depths runs more than they are (#183): top-level units share one go test,
// each test with data sets gets its own, at its own depth.
func TestUnitsCommandRun(t *testing.T) {
	for _, c := range []struct {
		name  string
		tests []string
		want  []string
	}{
		{"top-level", []string{"TestB", "TestA"}, []string{"^(TestA|TestB)$"}},
		{"data sets", []string{"TestCorpus/go/b", "TestCorpus/go/a"}, []string{"^(TestCorpus)$/^(go)$/^(a|b)$"}},
		{"top-level and data sets", []string{"TestA", "TestCorpus/go/a"}, []string{"^(TestA)$", "^(TestCorpus)$/^(go)$/^(a)$"}},
		{"data sets of two tests", []string{"TestX/a", "TestCorpus/go/a"}, []string{"^(TestCorpus)$/^(go)$/^(a)$", "^(TestX)$/^(a)$"}},
		{"data sets of two depths in one test", []string{"TestP/a", "TestP/b/c"}, []string{"^(TestP)$/^(a|b)$"}},
		{"quoted", []string{"TestX/a.b"}, []string{`^(TestX)$/^(a\.b)$`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var units []lang.Unit
			for _, name := range c.tests {
				units = append(units, lang.Unit{Package: "p", Test: name})
			}
			argv := Go{}.UnitsCommand("1m", units)
			// sh -c <script> sh <pattern>...: one go test per pattern.
			if len(argv) < 4 || argv[0] != "sh" || argv[1] != "-c" || argv[3] != "sh" || !slices.Equal(argv[4:], c.want) {
				t.Errorf("argv %q, want sh -c <script> sh %q", argv, c.want)
			}
		})
	}
}
