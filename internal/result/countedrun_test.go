package result

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// atFake is plainCounted's at for countedRun's tests: it gives results or
// problem, and counts its calls.
type atFake struct {
	results map[lang.UnitID]bool
	problem string
	calls   int
}

func (f *atFake) at([]lang.Unit) (map[lang.UnitID]bool, string) {
	f.calls++
	return f.results, f.problem
}

// A red that only a dropped failure makes red asks the base: a unit that
// passed plainly there keeps it red, one that failed there settles green
// (#1514). A problem there is the problem.
func TestCountedRun(t *testing.T) {
	green := func([]lang.Unit) lang.Result { return lang.Green }
	for _, c := range []struct {
		name    string
		at      atFake
		want    lang.Result
		problem string
	}{
		{"passed at base", atFake{results: map[lang.UnitID]bool{{"a", "TestOld"}: true}}, lang.Red, ""},
		{"failed at base", atFake{results: map[lang.UnitID]bool{{"a", "TestOld"}: false}}, lang.Green, ""},
		{"problem", atFake{problem: "no tree"}, lang.Red, "no tree"},
	} {
		t.Run(c.name, func(t *testing.T) {
			units := map[lang.UnitID]bool{{"a", "TestOld"}: false, {"a", "TestNew"}: true}
			counted := map[lang.UnitID]bool{{"a", "TestNew"}: true}
			r, _, problem := countedRun(lang.Red, "", units, counted, c.at.at, green)
			if r != c.want || problem != c.problem {
				t.Errorf("got %v %q, want %v %q", r, problem, c.want, c.problem)
			}
			if c.at.calls != 1 {
				t.Errorf("asked the base %d times, want once", c.at.calls)
			}
		})
	}
}

// A red that a counted failure keeps red asks nothing at the base (#1514).
func TestCountedRunStaysRed(t *testing.T) {
	var f atFake
	units := map[lang.UnitID]bool{{"a", "TestOld"}: false, {"a", "TestNew"}: false}
	counted := map[lang.UnitID]bool{{"a", "TestNew"}: false}
	r, _, problem := countedRun(lang.Red, "", units, counted, f.at, func([]lang.Unit) lang.Result { return lang.Green })
	if r != lang.Red || problem != "" || f.calls != 0 {
		t.Errorf("got %v %q with %d base runs, want red with none", r, problem, f.calls)
	}
}
