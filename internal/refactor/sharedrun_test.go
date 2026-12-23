package refactor

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// sharedRunFake is a lastGreenRun that keeps what each pass one gets and
// answers with missed.
type sharedRunFake struct {
	targets []map[string]cycle.Target
	after   []map[string]string
	missed  []lang.Mutant
}

func (f *sharedRunFake) none(map[string]cycle.Target) bool { return false }

func (f *sharedRunFake) passOne(targets map[string]cycle.Target, _ lang.Language, _ runner.Config, _ string, after map[string]string, keep func(lang.Mutant) bool) ([]lang.Mutant, string) {
	f.targets, f.after = append(f.targets, targets), append(f.after, maps.Clone(after))
	var left []lang.Mutant
	for _, m := range f.missed {
		if keep(m) {
			left = append(left, m)
		}
	}
	return left, ""
}

// Two changed test files whose tests ran one package give one pass one of
// it, of the functions of both, each once; each file's own pass one is the
// filter of that answer (#1799).
func TestSharedRunRunsAPackageOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": sinceCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
		{Package: ".", Test: "test_both", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "calc.toy", From: 5, To: 5}}},
	}}
	add, sub := lang.Mutant{File: "calc.toy", Line: 2}, lang.Mutant{File: "calc.toy", Line: 5}
	fake := &sharedRunFake{missed: []lang.Mutant{add, sub}}
	edited := map[string]string{"c_test.toy": twoAddTest}

	run := sharedRun(fake, toy.Toy{}, runner.Config{}, root, edited, cov, []editedTests{{".", []string{"test_sub"}}, {".", []string{"test_both"}}})

	for _, want := range []lang.Mutant{sub, add} {
		got, problem := run.passOne(nil, toy.Toy{}, runner.Config{}, root, nil, func(m lang.Mutant) bool { return m == want })
		if problem != "" || !reflect.DeepEqual(got, []lang.Mutant{want}) {
			t.Errorf("a file's pass one gave %v, problem %q; want %v", got, problem, want)
		}
	}
	if want := []map[string]cycle.Target{{".": {Funcs: []string{"add", "sub"}}}}; !reflect.DeepEqual(fake.targets, want) {
		t.Errorf("pass ones of %v, want %v", fake.targets, want)
	}
	if want := []map[string]string{{"calc.toy": sinceCalc, "c_test.toy": twoAddTest}}; !reflect.DeepEqual(fake.after, want) {
		t.Errorf("pass ones on %q, want %q", fake.after, want)
	}
}
