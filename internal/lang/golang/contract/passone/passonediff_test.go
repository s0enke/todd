package passone

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// diffCalc is a multi-line function with mutants on several lines; the edit
// below changes one line only, keeping TestCalc green (b + a == a + b). Its
// other lines (the untested if, the multiply, the subtraction) carry mutants a
// whole-package run would list, so their absence in diff mode is a real
// restriction, not an empty run.
const diffCalc = `package calc

func Calc(a, b int) int {
	s := a + b
	if s > 100 {
		s = s * 2
	}
	m := a - b
	_ = m
	return s
}
`

// Over a one-line edit of a multi-line function, the diff-mode run through
// the Selection's mutator over Diffing(Go) — todd's production shape (#361, #497, #1330) — leaves the
// same killed set and the same survivor set on the helper path
// (TODD_PASS_ONE=helper) as on the wrapper path, and lists no mutant outside the
// changed line (#1102). The helper lists through the diff-mode listing in the
// base repo and runs each mutant against the selected tests, so it must
// reproduce exactly what the wrapper's diff run does.
func TestPassOneDiffMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      diffCalc,
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestCalc(t *testing.T) {\n\tif Calc(2, 3) != 5 {\n\t\tt.Fatal(\"Calc\")\n\t}\n}\n",
	})
	const changedLine = 4 // s := a + b -> s := b + a
	edit := map[string]string{"calc/calc.go": strings.Replace(diffCalc, "a + b", "b + a", 1)}

	l := golang.Go{}
	set := func(env []string, parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
		t.Helper()
		dl, mutated := cycle.Diffing(l, root, cycle.Rev("HEAD"), edit)
		c := runner.ConfigFrom(env)
		cov := lang.CoverageMap{Packages: map[string]string{"example.com/calc/calc": "calc"}, Units: []lang.Unit{
			{Package: "example.com/calc/calc", Test: "TestCalc", Elapsed: 25 * time.Second, Ran: []lang.Block{{File: "calc/calc.go", From: 3, To: 12}}},
		}}
		run := mutation.NewSelection(dl, c, root, mutation.SelectionFacts{Map: cov}).Mutator()
		out, problem := mutation.Set(l, run, c, parse, root, "calc", mutated, []string{"Calc"}) // Calc: TestCalc ran it, so the run is of TestCalc alone
		if problem != "" {
			t.Fatal(problem)
		}
		return out
	}
	off, on := []string{"TODD_PASS_ONE=wrapper", "GOFLAGS="}, []string{"TODD_PASS_ONE=helper", "GOFLAGS="}

	killedOff, killedOn := set(off, l.ParseMutation), set(on, l.ParseMutation)
	survOff, survOn := set(off, l.ParseSurvivors), set(on, l.ParseSurvivors)

	if !maps.Equal(killedOff, killedOn) {
		t.Errorf("killed differ by mutator: helper %v, wrapper %v", byMutator(killedOn), byMutator(killedOff))
	}
	if !maps.Equal(survOff, survOn) {
		t.Errorf("survivors differ by mutator: helper %v, wrapper %v", byMutator(survOn), byMutator(survOff))
	}
	if len(killedOn) == 0 {
		t.Fatalf("want at least one mutant of the changed line; got none")
	}
	for _, s := range []map[lang.Mutant]bool{killedOn, survOn} {
		for m := range s {
			if m.Line != changedLine {
				t.Errorf("mutant %s on line %d; want only the changed line %d — diff mode must exclude the rest", m.Mutator, m.Line, changedLine)
			}
		}
	}
}
