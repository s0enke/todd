package covcache

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// CoveringTests are the covering units of each of lines (Q102): its own;
// for a line with none, those of the lines standing for it, each unit
// once, from one standing call for all such lines. A line standing gives
// lines for has a key, with no units if none ran them (#853); one it gives
// no lines is ignored; one it leaves out, or with no standing (a language
// without the answer), has no key.
func CoveringTests(cov lang.CoverageMap, lines []lang.Line, standing func([]lang.Line) (map[lang.Line][]lang.Line, error)) (map[lang.Line][]lang.Unit, map[lang.Line]bool, error) {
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
		by, ok := stands[l]
		if ok && len(by) == 0 {
			ignored[l] = true
		}
		if len(by) > 0 {
			covering[l] = []lang.Unit{} // its uses, even if no unit ran them (#853)
		}
		for _, s := range by {
			for _, u := range Covering(cov.Units, lang.Mutant{File: s.File, Line: s.Line}) {
				if !slices.ContainsFunc(covering[l], func(v lang.Unit) bool { return v.Package == u.Package && v.Test == u.Test }) {
					covering[l] = append(covering[l], u)
				}
			}
		}
	}
	return covering, ignored, nil
}
