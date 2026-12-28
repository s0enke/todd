package covcache

import (
	"maps"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// EmbeddedUnits are, for each file of cov a copy may run unseen, the units
// covering one of its lines in content (Q105), each once: its own and those
// of the lines standing for it, from one standing call. A file nothing uses
// has no units. A file whose content is not given, or with a line standing
// leaves out, has no entry: who covers it is unknown. So has every file with
// no standing (a language without the answer).
func EmbeddedUnits(cov lang.CoverageMap, content map[string]string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) (map[string][]lang.Unit, error) {
	var lines []lang.Line
	for _, f := range cov.Unseen {
		n := 0
		for range strings.Lines(content[f]) {
			n++
			lines = append(lines, lang.Line{File: f, Line: n})
		}
	}
	var stands map[lang.Line]lang.Stand
	ask := standing
	if standing != nil {
		ask = func(lines []lang.Line) (_ map[lang.Line]lang.Stand, err error) {
			stands, err = standing(lines)
			return stands, err
		}
	}
	covering, _, err := CoveringTests(cov, lines, ask) // asks all lines: each is of an unseen file
	if err != nil {
		return nil, err
	}
	units, unknown := map[string][]lang.Unit{}, map[string]bool{}
	seen := map[string]map[lang.UnitID]bool{}
	for _, l := range lines {
		if _, ok := stands[l]; !ok {
			unknown[l.File] = true
		}
		if seen[l.File] == nil {
			seen[l.File], units[l.File] = map[lang.UnitID]bool{}, nil
		}
		for _, u := range covering[l] {
			if id := (lang.UnitID{u.Package, u.Test}); !seen[l.File][id] {
				seen[l.File][id] = true
				units[l.File] = append(units[l.File], u)
			}
		}
	}
	maps.DeleteFunc(units, func(f string, _ []lang.Unit) bool { return unknown[f] })
	return units, nil
}
