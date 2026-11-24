package covcache

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// CoveringTests are the covering units of each of lines (Q102): its own;
// for a line with none, those of the lines standing for it and the map's
// units of the tests standing for it, each unit once, from one standing
// call for all such lines. A line standing gives lines or tests for has a
// key, with no units if none ran them (#853, #857); one it gives neither
// is ignored; one it leaves out, or with no standing (a language without
// the answer), has no key.
func CoveringTests(cov lang.CoverageMap, lines []lang.Line, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) (map[lang.Line][]lang.Unit, map[lang.Line]bool, error) {
	covered := func(file string, n int) []lang.Unit { return Covering(cov.Units, lang.Mutant{File: file, Line: n}) }
	called := func(tests []lang.Unit) []lang.Unit { // the map's units of tests, in its order
		var out []lang.Unit
		for _, u := range cov.Units {
			if slices.ContainsFunc(tests, func(n lang.Unit) bool { return n.Package == u.Package && n.Test == u.Test }) {
				out = append(out, u)
			}
		}
		return out
	}
	covering := map[lang.Line][]lang.Unit{}
	var bare []lang.Line // the lines no unit ran
	for _, l := range lines {
		if units := covered(l.File, l.Line); len(units) > 0 {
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
		if ok && !ignored[l] {
			covering[l] = []lang.Unit{} // its uses and tests, even if no unit ran them (#853, #857)
		}
		var units []lang.Unit
		for _, s := range st.Lines {
			units = append(units, covered(s.File, s.Line)...)
		}
		units = append(units, called(st.Tests)...)
		for _, u := range units {
			if !slices.ContainsFunc(covering[l], func(v lang.Unit) bool { return v.Package == u.Package && v.Test == u.Test }) {
				covering[l] = append(covering[l], u)
			}
		}
	}
	return covering, ignored, nil
}
