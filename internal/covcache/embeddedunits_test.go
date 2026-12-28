package covcache

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// embedding is a map with embedded files a.txt and b.txt, and the units
// that ran a.txt's line 2 and the lines 10 and 11 of p.go.
func embedding() lang.CoverageMap {
	return lang.CoverageMap{Unseen: []string{"a.txt", "b.txt"}, Units: []lang.Unit{
		{Package: "a", Test: "TestOwn", Ran: []lang.Block{{File: "a.txt", From: 2, To: 2}}},
		{Package: "p", Test: "TestUse", Ran: []lang.Block{{File: "p.go", From: 10, To: 11}}},
		{Package: "q", Test: "TestNone", Ran: []lang.Block{{File: "q.go", From: 1, To: 1}}},
	}}
}

// The units covering an embedded file are those of each of its lines
// (Q105), each once: its own and those of the lines standing for it. A file
// nothing uses has none. A file with a line that has no answer, or whose
// content is not known, has no entry.
func TestEmbeddedUnitsByFile(t *testing.T) {
	a1, a2, b1 := lang.Line{File: "a.txt", Line: 1}, lang.Line{File: "a.txt", Line: 2}, lang.Line{File: "b.txt", Line: 1}
	use := func(n int) lang.Stand { return lang.Stand{Lines: []lang.Line{{File: "p.go", Line: n}}} }
	for _, tc := range []struct {
		name    string
		content map[string]string
		stands  map[lang.Line]lang.Stand
		want    map[string][]string
	}{
		{"own and standing", map[string]string{"a.txt": "1\n2\n", "b.txt": "1\n"}, map[lang.Line]lang.Stand{a1: use(10), a2: use(11), b1: use(12)}, map[string][]string{"a.txt": {"TestOwn", "TestUse"}, "b.txt": {}}},
		{"nothing uses it", map[string]string{"a.txt": "1\n", "b.txt": "1\n"}, map[lang.Line]lang.Stand{a1: {}, b1: use(10)}, map[string][]string{"a.txt": {}, "b.txt": {"TestUse"}}},
		{"a line left out", map[string]string{"a.txt": "1\n2\n", "b.txt": "1\n"}, map[lang.Line]lang.Stand{a1: use(10), b1: use(10)}, map[string][]string{"b.txt": {"TestUse"}}},
		{"content not known", map[string]string{"b.txt": "1\n"}, map[lang.Line]lang.Stand{b1: use(10)}, map[string][]string{"b.txt": {"TestUse"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			units, err := EmbeddedUnits(embedding(), tc.content, func([]lang.Line) (map[lang.Line]lang.Stand, error) { return tc.stands, nil })

			got := map[string][]string{}
			for f, us := range units {
				got[f] = []string{}
				for _, u := range us {
					got[f] = append(got[f], u.Test)
				}
				slices.Sort(got[f])
			}
			if err != nil || !maps.EqualFunc(got, tc.want, slices.Equal) {
				t.Errorf("got %v (%v), want %v", got, err, tc.want)
			}
		})
	}
}

// Without a standing answer no embedded file has an entry: an error is the
// caller's, and a language without the answer gives none.
func TestEmbeddedUnitsWithoutStanding(t *testing.T) {
	content := map[string]string{"a.txt": "1\n2\n"}
	broken := errors.New("no answer")

	if units, err := EmbeddedUnits(embedding(), content, nil); len(units) != 0 || err != nil {
		t.Errorf("no standing: got %v (%v), want none", units, err)
	}
	if units, err := EmbeddedUnits(embedding(), content, func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, broken }); len(units) != 0 || !errors.Is(err, broken) {
		t.Errorf("an error: got %v (%v), want %v", units, err, broken)
	}
}

// Standing is asked once for all lines, and not at all for a map without
// embedded files: the answer is a tool run.
func TestEmbeddedUnitsAsksStandingOnce(t *testing.T) {
	asked := 0
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) { asked++; return nil, nil }

	_, _ = EmbeddedUnits(lang.CoverageMap{}, nil, standing)
	if asked != 0 {
		t.Errorf("asked %d times without embedded files, want 0", asked)
	}
	_, _ = EmbeddedUnits(embedding(), map[string]string{"a.txt": "1\n2\n", "b.txt": "1\n"}, standing)
	if asked != 1 {
		t.Errorf("asked %d times for two files, want 1", asked)
	}
}
