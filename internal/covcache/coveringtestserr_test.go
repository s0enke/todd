package covcache

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// An answer that fails fails the lookup: the lines it was asked for get no
// covering tests from a guess (#852).
func TestCoveringTestsAnswerFails(t *testing.T) {
	failed := errors.New("no answer")
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, failed }

	_, _, err := covermap.CoveringTests(lang.CoverageMap{}, []lang.Line{{File: "p.go", Line: 3}}, standing)

	if !errors.Is(err, failed) {
		t.Errorf("err %v, want %v", err, failed)
	}
}
