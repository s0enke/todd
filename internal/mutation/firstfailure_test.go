package mutation

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// firstFailures is Go that counts its runs that stop at the first failing
// test.
type firstFailures struct {
	golang.Go
	n *atomic.Int32
}

// FirstFailureCommand is FirstFailureCommandD at the limit timeout
// (#522's expand step).
func (f firstFailures) FirstFailureCommand(timeout string, units []lang.Unit) []string {
	d, _ := time.ParseDuration(timeout)
	return f.FirstFailureCommandD(func([]lang.Unit) time.Duration { return d }, units)
}

func (f firstFailures) FirstFailureCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	f.n.Add(1)
	return f.Go.FirstFailureCommandD(limit, units)
}

// hiding is a language adapter that wraps another for its mutation run, as
// diff mode or the test selection do: it has none of its optional
// interfaces.
type hiding struct{ lang.Language }

// Only the mutation run goes through its wrapper: pass 2 runs the adapter
// itself, so its runs still stop at the first failing test (Q80). TestAdd
// detects no mutant of Add, so each reaches pass 2.
func TestSurvivorsPass2RunsTheAdapterNotTheMutationWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n",
	})
	l := firstFailures{n: &atomic.Int32{}}

	_, problem := SurvivorsWith(l, hiding{l}, runner.LoadConfig(), root, map[string]string{}, nil, map[string]cycle.Target{".": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem != "" || l.n.Load() == 0 {
		t.Errorf("problem %q, %d pass 2 runs that stop at the first failure; want some", problem, l.n.Load())
	}
}

// A mutant's runs only ask whether any test fails: pass 2 and Q71's runs
// stop at the first failing test (Q80).
func TestMutantRunsStopAtFirstFailure(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	m := lang.Mutant{ID: "add-sub", File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	l, c := firstFailures{n: &atomic.Int32{}}, runner.LoadConfig()

	left, problem := SurvivingAllTests(l, c, root, map[string]string{}, []lang.Mutant{m})
	if problem != "" || len(left) != 0 || l.n.Load() == 0 {
		t.Errorf("pass 2: survivors %v, problem %q, %d runs that stop at the first failure; want none, some", left, problem, l.n.Load())
	}
	l.n.Store(0)
	caught, problem := Caught(l, c, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
	})
	if problem != "" || !slices.Equal(caught, []bool{true}) || l.n.Load() == 0 {
		t.Errorf("Q71: caught %v, problem %q, %d runs that stop at the first failure; want caught, some", caught, problem, l.n.Load())
	}
}
