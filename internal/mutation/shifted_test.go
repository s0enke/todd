package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit that shifts lines (#620): the map is of the tree after
// the edit, the file on disk still the one before it. The tests that ran
// the edit's functions (Mul, Sub) are named by the edited file's new
// content, so TestSub is picked for Sub's new lines, not TestNeg.
func TestTestsRunningInNamesFuncsOfTheEditedFile(t *testing.T) {
	before := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n\nfunc Neg(a int) int {\n\treturn -a\n}\n"
	after := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n\nfunc Sub(a, b int) int {\n\treturn a + -b\n}\n\nfunc Neg(a int) int {\n\treturn -a\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": before,
	})
	ran := func(test string, from, to int) lang.Unit {
		return lang.Unit{Package: "example.com/calc", Test: test, Elapsed: time.Second, Ran: []lang.Block{{File: "calc.go", From: from, To: to}}}
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": "."},
		Units:    []lang.Unit{ran("TestAdd", 3, 5), ran("TestMul", 7, 9), ran("TestSub", 11, 13), ran("TestNeg", 15, 17)},
	}

	got := TestsRunningIn(golang.Go{}, runner.Config{}, cov, root, ".", "calc.go", after, []string{"Mul", "Sub"})

	r, ok := got.(running)
	if want := []string{"TestMul", "TestSub"}; !ok || !slices.Equal(r.tests, want) {
		t.Errorf("got %#v, want a run of only %v", got, want)
	}
}
