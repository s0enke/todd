package covcache

import "github.com/s0enke/todd/internal/lang"

// CoveringTests is CoveringTestsBy for a standing that answers lines only.
func CoveringTests(cov lang.CoverageMap, lines []lang.Line, standing func([]lang.Line) (map[lang.Line][]lang.Line, error)) (map[lang.Line][]lang.Unit, map[lang.Line]bool, error) {
	return CoveringTestsBy(cov, lines, LinesOnly(standing))
}

// LinesOnly is a standing that answers lines only as one answering Stand;
// nil if standing is. Temporary (#857): it goes once every standing
// answers Stand.
func LinesOnly(standing func([]lang.Line) (map[lang.Line][]lang.Line, error)) func([]lang.Line) (map[lang.Line]lang.Stand, error) {
	if standing == nil {
		return nil
	}
	return func(asked []lang.Line) (map[lang.Line]lang.Stand, error) {
		by, err := standing(asked)
		out := map[lang.Line]lang.Stand{}
		for l, ls := range by {
			out[l] = lang.Stand{Lines: ls}
		}
		return out, err
	}
}
