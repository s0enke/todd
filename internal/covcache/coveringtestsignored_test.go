package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A line whose answer gives neither lines nor tests is ignored and has no
// key (Q102): nothing uses it, so it is not unrun either.
func TestCoveringTestsIgnoredHasNoKey(t *testing.T) {
	unused := lang.Line{File: "p.go", Line: 5}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{unused: {}}, nil
	}

	got, ignored, err := covermap.CoveringTests(lang.CoverageMap{}, []lang.Line{unused}, standing)

	if _, keyed := got[unused]; err != nil || keyed || !ignored[unused] {
		t.Errorf("got %v, ignored %v (%v); want %v ignored, no key", got, ignored, err, unused)
	}
}
