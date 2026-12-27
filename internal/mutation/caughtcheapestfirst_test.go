package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// orderPassOne is spanPassOne that records the packages of its helper runs in
// their order, and the last CPU limit of each package's run (#238).
type orderPassOne struct {
	spanPassOne
	order  *[]string
	limits map[string]time.Duration
}

func newOrderPassOne(scripts map[string]string) orderPassOne {
	return orderPassOne{newSpanPassOne(scripts), &[]string{}, map[string]time.Duration{}}
}

func (p orderPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return orderPassOneRun{spanPassOneRun{p.spanPassOne, run}, p.order, p.limits}
}

// orderPassOneRun is orderPassOne's helper run of one PassOneRun.
type orderPassOneRun struct {
	spanPassOneRun
	order  *[]string
	limits map[string]time.Duration
}

func (r orderPassOneRun) Mutation(pkg string, funcs []string) ([]string, string) {
	*r.order = append(*r.order, pkg)
	r.limits[pkg] = r.run.CPULimit
	return r.spanPassOneRun.Mutation(pkg, funcs)
}

// ranIDs are the ids of the mutants in the last helper run of pkg.
func (p orderPassOne) ranIDs(pkg string) []string {
	var ids []string
	for _, m := range p.ran[pkg] {
		ids = append(ids, m.Mutant.ID)
	}
	return ids
}

// unitCPU is the unit of test in pkg with a CPU time of sec seconds.
func unitCPU(pkg, test string, sec int) lang.Unit {
	return lang.Unit{Package: pkg, Test: test, CPU: time.Duration(sec) * time.Second}
}

// Pass one of Caught runs the test packages in the order of their cost, the
// cheapest first (#238): the sum of the CPU times of a package's units, each
// unit once. Equal costs go by name.
func TestCaughtPassOneCheapestPackageFirst(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.PassOne = true
	survived := "printf 's m1\\ns m2\\n' > report"
	for _, tc := range []struct {
		name  string
		units map[string][]lang.Unit
		want  []string
	}{
		// a costs 2+2 s, more than z's one unit; z's unit, of both mutants, counts once.
		{"by cost", map[string][]lang.Unit{
			"m1": {unitCPU("a", "test_add", 2), unitCPU("a", "test_weak", 2), unitCPU("z", "test_weak", 3)},
			"m2": {unitCPU("z", "test_weak", 3)},
		}, []string{"z", "a"}},
		{"equal costs", map[string][]lang.Unit{
			"m1": {unitCPU("d", "test_add", 1), unitCPU("b", "test_add", 1), unitCPU("e", "test_add", 1)},
			"m2": {unitCPU("c", "test_add", 1), unitCPU("a", "test_add", 1)},
		}, []string{"a", "b", "c", "d", "e"}},
	} {
		packages, scripts := map[string]string{}, map[string]string{}
		for _, pkg := range tc.want {
			packages[pkg], scripts[pkg] = pkg, survived
		}
		l := newOrderPassOne(scripts)

		_, problem := Caught(git.Adapter{}, l, c, packages, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return tc.units[m.ID] })

		if problem != "" || !slices.Equal(*l.order, tc.want) {
			t.Errorf("%s: helper runs of %v, problem %q; want %v", tc.name, *l.order, problem, tc.want)
		}
	}
}

// A mutant that a package caught, killed or removed by its type check, does
// not go to the later packages (#238). Its units there still count for the CPU
// limit: the limit of the others does not depend on an earlier catch. A
// package with no mutant left gets no run. A mutant that a
// package did not catch, or that a failed run did not name, goes on. The
// verdicts are the reports': m1's own run, of weak tests, would survive and
// m2's, of test_add, would be caught.
func TestCaughtPassOneSkipsCaughtMutants(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.PassOne = true
	m1, m2 := unitCPU("a", "test_weak", 5), unitCPU("a", "test_add", 7)
	units := map[string][]lang.Unit{"m1": {unitCPU("z", "test_weak", 1), m1}, "m2": {unitCPU("z", "test_add", 1), m2}}
	for _, tc := range []struct {
		name  string
		z, a  string // the helper runs' scripts, z's first
		want  []bool
		order []string
		inA   []string // the mutants of a's run
		limit time.Duration
	}{
		{"killed", "printf 'k m1\\ns m2\\n' > report", "printf 's m2\\n' > report", []bool{true, false}, []string{"z", "a"}, []string{"m2"}, runner.CPULimit([]lang.Unit{m1, m2})},
		{"removed", "printf 'r m1\\ns m2\\n' > report", "printf 's m2\\n' > report", []bool{true, false}, []string{"z", "a"}, []string{"m2"}, runner.CPULimit([]lang.Unit{m1, m2})},
		{"none left", "printf 'k m1\\nr m2\\n' > report", "exit 3", []bool{true, true}, []string{"z"}, nil, 0},
		{"survived", "printf 's m1\\ns m2\\n' > report", "printf 's m1\\ns m2\\n' > report", []bool{false, false}, []string{"z", "a"}, []string{"m1", "m2"}, runner.CPULimit([]lang.Unit{m1, m2})},
		{"failed", "exit 3", "printf 'k m1\\nk m2\\n' > report", []bool{true, true}, []string{"z", "a"}, []string{"m1", "m2"}, runner.CPULimit([]lang.Unit{m1, m2})},
	} {
		l := newOrderPassOne(map[string]string{"z": tc.z, "a": tc.a})

		got, problem := Caught(git.Adapter{}, l, c, map[string]string{"a": "a", "z": "z"}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

		if problem != "" || !slices.Equal(got, tc.want) {
			t.Errorf("%s: caught %v, problem %q; want %v", tc.name, got, problem, tc.want)
		}
		if !slices.Equal(*l.order, tc.order) || !slices.Equal(l.ranIDs("a"), tc.inA) || l.limits["a"] != tc.limit {
			t.Errorf("%s: helper runs of %v, a's of %v at CPU limit %v; want %v, %v at %v", tc.name, *l.order, l.ranIDs("a"), l.limits["a"], tc.order, tc.inA, tc.limit)
		}
	}
}

// The stored report of a package is keyed by its whole group, also by the
// mutants an earlier package caught (#238). The same check again runs no
// helper. After a first check whose run of z failed, which stores nothing, a's
// report holds m1 too: the second check catches m1 in z and still finds it.
func TestCaughtPassOneStoredReportsAfterASkip(t *testing.T) {
	root := caughtInRoot(t)
	units := map[string][]lang.Unit{"m1": {unitCPU("z", "test_weak", 1), unitCPU("a", "test_weak", 5)}, "m2": {unitCPU("a", "test_add", 5)}}
	for _, tc := range []struct {
		name, first string // z's script in the first check
		want        []string
	}{
		{"same", "printf 'k m1\\n' > report", []string{"z", "a"}},
		{"failed first", "exit 3", []string{"z", "a", "z"}},
	} {
		c := caughtStoreConfig(t)
		l := newOrderPassOne(map[string]string{"z": tc.first, "a": "printf 'k m1\\ns m2\\n' > report"})

		for i := range 2 {
			c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
			got, problem := Caught(git.Adapter{}, l, c, map[string]string{"a": "a", "z": "z"}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })
			if problem != "" || !slices.Equal(got, []bool{true, false}) {
				t.Errorf("%s: check %d: caught %v, problem %q; want [true false]", tc.name, i+1, got, problem)
			}
			l.scripts["z"] = "printf 'k m1\\n' > report"
		}

		if !slices.Equal(*l.order, tc.want) {
			t.Errorf("%s: helper runs of %v; want %v", tc.name, *l.order, tc.want)
		}
	}
}
