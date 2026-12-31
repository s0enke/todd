package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A line the answer gives lines for keeps its key, with no units when no
// unit ran any of them (#853): a declaration whose uses no test runs. A
// line the answer leaves out has no key: no declaration.
func TestCoveringTestsKeysAnsweredLines(t *testing.T) {
	used, left := lang.Line{File: "p.go", Line: 3}, lang.Line{File: "p.go", Line: 4}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{used: {Lines: []lang.Line{{File: "p.go", Line: 20}}}}, nil
	}

	got, _, err := covermap.CoveringTests(lang.CoverageMap{}, []lang.Line{used, left}, standing)

	units, keyed := got[used]
	if _, leftKeyed := got[left]; err != nil || !keyed || len(units) != 0 || leftKeyed {
		t.Errorf("got %v (%v), want %v keyed with no units and %v not keyed", got, err, used, left)
	}
}
