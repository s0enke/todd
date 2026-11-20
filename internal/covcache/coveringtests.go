package covcache

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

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

// CoveringTestsBy are the covering units of each of lines (Q102): its own;
// for a line with none, those of the lines standing for it and the map's
// units of the tests standing for it, each unit once, from one standing
// call for all such lines. A line standing gives lines for has a key, with
// no units if none ran them (#853); one it gives neither lines nor tests
// is ignored; one it leaves out, or with no standing (a language without
// the answer), has no key.
func CoveringTestsBy(cov lang.CoverageMap, lines []lang.Line, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) (map[lang.Line][]lang.Unit, map[lang.Line]bool, error) {
	covering := map[lang.Line][]lang.Unit{}
	var bare []lang.Line // the lines no unit ran
	for _, l := range lines {
		if units := Covering(cov.Units, lang.Mutant{File: l.File, Line: l.Line}); len(units) > 0 {
			covering[l] = units
		} else {
			bare = append(bare, l)
		}
	}
	ignored := map[lang.Line]bool{}
	if standing == nil || len(bare) == 0 {
		return covering, ignored, nil
	}
	stands, err := standing(bare)
	if err != nil {
		return nil, nil, err
	}
	for _, l := range bare {
		st, ok := stands[l]
		if ok && len(st.Lines) == 0 && len(st.Tests) == 0 {
			ignored[l] = true
		}
		if len(st.Lines) > 0 {
			covering[l] = []lang.Unit{} // its uses, even if no unit ran them (#853)
		}
		var units []lang.Unit
		for _, s := range st.Lines {
			units = append(units, Covering(cov.Units, lang.Mutant{File: s.File, Line: s.Line})...)
		}
		for _, u := range cov.Units {
			if slices.ContainsFunc(st.Tests, func(n lang.Unit) bool { return n.Package == u.Package && n.Test == u.Test }) {
				units = append(units, u)
			}
		}
		for _, u := range units {
			if !slices.ContainsFunc(covering[l], func(v lang.Unit) bool { return v.Package == u.Package && v.Test == u.Test }) {
				covering[l] = append(covering[l], u)
			}
		}
	}
	return covering, ignored, nil
}
