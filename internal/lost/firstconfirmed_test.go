package lost

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// oneUnit gives every mutant one test to run, so none is confirmed at zero
// cost and the caught runs decide.
func oneUnit(lang.Mutant) []lang.Unit {
	return []lang.Unit{{Package: "example.com/calc", Test: "TestA"}}
}

// firstConfirmed is the first lost mutant that stands when the tests before
// the edit are rerun alone (#549, Q89): one confirmed loss is enough, so it
// stops there and the rest never run. In (file, line, id) order m1 is first
// and stands, so m2 and m3 never reach caught.
func TestFirstConfirmedStopsAtTheFirst(t *testing.T) {
	m1 := lang.Mutant{File: "calc.go", Line: 4, Mutator: "statement/remove"}
	m2 := lang.Mutant{File: "calc.go", Line: 8, Mutator: "statement/remove"}
	m3 := lang.Mutant{File: "calc.go", Line: 12, Mutator: "statement/remove"}
	var ran [][]lang.Mutant

	got, problem := firstConfirmed([]lang.Mutant{m2, m3, m1}, oneUnit, func(ms []lang.Mutant, _ func(lang.Mutant) []lang.Unit) ([]bool, string) {
		ran = append(ran, ms)
		hit := make([]bool, len(ms))
		for i := range hit {
			hit[i] = true // every mutant that runs stands
		}
		return hit, ""
	})

	if problem != "" || !slices.Equal(got, []lang.Mutant{m1}) {
		t.Errorf("confirmed %v (%q), want only %v, the first that stands", got, problem, m1)
	}
	if len(ran) != 1 || !slices.Equal(ran[0], []lang.Mutant{m1}) {
		t.Errorf("caught runs %v, want one run of only %v: the rest need not run", ran, m1)
	}
}

// When no lost mutant stands, every one with tests runs and none is confirmed,
// so the allow path is unchanged. Each runs alone, in (file, line, id) order:
// mLine before mID (lower line), mID before mTie (same file and line, lower
// id), mTie before mFile (a.go before b.go).
func TestFirstConfirmedTriesAllWhenNoneStands(t *testing.T) {
	mLine := lang.Mutant{File: "a.go", Line: 4, ID: "z"}
	mID := lang.Mutant{File: "a.go", Line: 9, ID: "x"}
	mTie := lang.Mutant{File: "a.go", Line: 9, ID: "y"}
	mFile := lang.Mutant{File: "b.go", Line: 1, ID: "a"}
	var ran [][]lang.Mutant

	got, problem := firstConfirmed([]lang.Mutant{mFile, mTie, mID, mLine}, oneUnit, func(ms []lang.Mutant, _ func(lang.Mutant) []lang.Unit) ([]bool, string) {
		ran = append(ran, ms)
		return make([]bool, len(ms)), "" // none stands
	})

	if problem != "" || len(got) != 0 {
		t.Errorf("confirmed %v (%q), want none: nothing stood", got, problem)
	}
	want := [][]lang.Mutant{{mLine}, {mID}, {mTie}, {mFile}}
	if !slices.EqualFunc(ran, want, slices.Equal) {
		t.Errorf("caught runs %v, want each alone in (file, line, id) order %v", ran, want)
	}
}

// A lost mutant with no tests to run keeps mutago's kill and stands at zero
// cost, so it is taken before any run even when it sorts last: caught never
// runs.
func TestFirstConfirmedTakesNoUnitsMutantFirst(t *testing.T) {
	withTests := lang.Mutant{File: "calc.go", Line: 4, Mutator: "statement/remove"}
	noTests := lang.Mutant{File: "calc.go", Line: 12, Mutator: "statement/remove"}
	units := func(m lang.Mutant) []lang.Unit {
		if m == withTests {
			return []lang.Unit{{Package: "example.com/calc", Test: "TestA"}}
		}
		return nil
	}

	got, problem := firstConfirmed([]lang.Mutant{withTests, noTests}, units, func(ms []lang.Mutant, _ func(lang.Mutant) []lang.Unit) ([]bool, string) {
		t.Error("caught ran; want a no-units mutant confirmed at zero cost")
		return make([]bool, len(ms)), ""
	})

	if problem != "" || !slices.Equal(got, []lang.Mutant{noTests}) {
		t.Errorf("confirmed %v (%q), want only the no-units mutant %v", got, problem, noTests)
	}
}

// A rerun that can't be judged is a problem, never a confirmed or dropped
// loss.
func TestFirstConfirmedRerunProblem(t *testing.T) {
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "statement/remove"}

	got, problem := firstConfirmed([]lang.Mutant{m}, oneUnit, func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return nil, "todd could not run the tests"
	})

	if problem != "todd could not run the tests" || got != nil {
		t.Errorf("confirmed %v, problem %q; want none and the rerun's problem", got, problem)
	}
}
