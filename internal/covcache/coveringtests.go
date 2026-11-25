package covcache

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// CoveringTests are the covering units of each of lines (Q102): its own;
// for a line with none, or in a file a copy may run unseen (Q105, #920),
// also those of the lines standing for it and the map's units of the tests
// standing for it, each unit once, from one standing call for all such
// lines. A line with no units of its own that standing gives lines or
// tests for has a key, with no units if none ran them (#853, #857); one it
// gives neither is ignored; one it leaves out, or with no standing (a
// language without the answer), has no key.
func CoveringTests(cov lang.CoverageMap, lines []lang.Line, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) (map[lang.Line][]lang.Unit, map[lang.Line]bool, error) {
	x := indexOf(cov.Units) // once: a scan per line took minutes on a large map (#929)
	covered, called := x.covering, x.called
	covering := map[lang.Line][]lang.Unit{}
	var bare, unseen []lang.Line // the lines no unit ran; those a copy may run unseen
	for _, l := range lines {
		units := covered(l.File, l.Line)
		if len(units) == 0 {
			bare = append(bare, l)
			continue
		}
		covering[l] = units
		if slices.Contains(cov.Unseen, l.File) {
			unseen = append(unseen, l)
		}
	}
	ignored := map[lang.Line]bool{}
	ask := slices.Concat(bare, unseen)
	if standing == nil || len(ask) == 0 {
		return covering, ignored, nil
	}
	stands, err := standing(ask)
	if err != nil {
		return nil, nil, err
	}
	join := func(l lang.Line, st lang.Stand) { // the units standing for l, each once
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
	for _, l := range bare {
		st, ok := stands[l]
		if ok && len(st.Lines) == 0 && len(st.Tests) == 0 {
			ignored[l] = true
		}
		if ok && !ignored[l] {
			covering[l] = []lang.Unit{} // its uses and tests, even if no unit ran them (#853, #857)
		}
		join(l, st)
	}
	for _, l := range unseen {
		join(l, stands[l])
	}
	return covering, ignored, nil
}
