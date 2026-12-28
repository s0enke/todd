package mutation

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// waitingPassOne is a partialReported that is a lang.Resolver, so its
// packages take slots. Its helper reports the records full has for the run's
// functions; a run that defers its reruns reports mul's mutant as timed out.
type waitingPassOne struct {
	partialReported
	full map[string]string
}

var _ lang.Resolver = waitingPassOne{}

func (w waitingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return recordsRun{full: w.full, deferred: run.Reruns == "defer"}
}

func (waitingPassOne) Rerun(argv []string, _ string) []string { return argv }

func (waitingPassOne) Planned(argv []string, _ lang.MutationRun) []string { return argv }

// Resolve: a timed-out mutant takes the record of its rerun.
func (waitingPassOne) Resolve(b []byte, reruns map[string][]byte) ([]byte, error) {
	var out strings.Builder
	for line := range strings.Lines(string(b)) {
		if !strings.HasPrefix(line, "timedout ") {
			out.WriteString(line)
			continue
		}
		ms, err := recordsOf([]byte(line), "timedout")
		if err != nil {
			return nil, err
		}
		for rerun := range strings.Lines(string(reruns[ms[0].ID])) {
			if again, err := recordsOf([]byte(rerun), "survived"); err == nil && slices.Equal(again, ms) {
				out.WriteString(rerun)
			}
		}
	}
	return []byte(out.String()), nil
}

// recordsRun is a helper run that writes the records full has for its
// functions; deferred, mul's mutant is timed out.
type recordsRun struct {
	lang.Language
	full     map[string]string
	deferred bool
}

func (r recordsRun) Mutation(_ string, funcs []string) ([]string, string) {
	b := ""
	for _, f := range funcs {
		record := r.full[f]
		if r.deferred && f == "mul" {
			record = strings.Replace(record, "survived", "timedout", 1)
		}
		b += record
	}
	return []string{"sh", "-c", "printf %s \"$1\" > report", "sh", b}, "report"
}

// waitingCalc is a package with one mutant in each function, and
// waitingRecords are the records of a full run of it.
const waitingCalc = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n"

var waitingRecords = map[string]string{
	"add": "survived calc.toy 2 \techo $(($1 + $2))\n",
	"sub": "killed calc.toy 5 \techo $(($1 - $2))\n",
	"mul": "survived calc.toy 8 \techo $(($1 * $2))\n",
}

// While a package waits for the slot of another to rerun its timed-out
// mutant alone, the answers of its finished functions are in the store
// (#2141, #2138). A second run with the same keys takes them, runs only the
// function with the timed-out mutant, and gives the survivors of a full run.
// Without a second run, the first one ends as before and stores the function
// that was left.
func TestMappedPackageOfStoresFinishedFunctionsWhileTheRerunAloneWaits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		second bool // a second run while the first one waits
	}{{"a second run meanwhile", true}, {"no second run", false}} {
		t.Run(tc.name, func(t *testing.T) { storesWhileWaiting(t, tc.second) })
	}
}

func storesWhileWaiting(t *testing.T, second bool) {
	root := fixture.Committed(t, map[string]string{"calc.toy": waitingCalc, "calc_test.toy": ". ./calc.toy\ntest_calc() {\n\t:\n}\n"})
	l := waitingPassOne{full: waitingRecords}
	plain := runner.LoadConfig()
	plain.TestTimeout, plain.MutationTimeout, plain.PassOne, plain.Cache = time.Minute, time.Minute, true, t.TempDir()
	parallel, slots := slotsOf(l, plain)

	// pass is pass one of the package under c: the functions it had to run,
	// the lines of its survivors and its problem. A probe runs nothing. stored
	// is called when the helper's report was taken.
	pass := func(c runner.Config, probe bool, stored func()) (missed []string, lines []int, problem string) {
		units := []lang.Unit{{Package: ".", Test: "test_calc", Elapsed: time.Second, CPU: time.Second}}
		port := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}}}
		r := mappedRun{
			argv:      func(f string) []string { return []string{"run", f} },
			survivors: l.ParseSurvivors,
			set: func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
				missed = slices.Clone(funcs)
				if probe {
					return nil, "a probe"
				}
				taken := func(b []byte) {
					known(b)
					stored()
				}
				return setByAsking(taken, port, git.Adapter{}, l, plainSelection(l, c, root), c, parse, root, ".", nil, funcs)
			},
		}
		oc := (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c)
		all := func(lang.Mutant) bool { return true }
		left, problem := mappedPackageOf(l, c, oc, root, ".", []string{"add", "mul", "sub"}, "ids", map[string]string{}, map[string]string{}, all, r)
		for _, m := range left {
			lines = append(lines, m.Line)
		}
		slices.Sort(lines)
		return missed, lines, problem
	}

	if !slots.TryAcquire(passOnePackages) { // the package's own slot, and all the others another package's
		t.Fatal("no free slots")
	}
	var firstLines []int
	var firstProblem string
	stored, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		_, firstLines, firstProblem = pass(parallel, false, func() { close(stored) })
	}()
	free := sync.OnceFunc(func() {
		slots.Release(passOnePackages - 1)
		<-ended
	})
	defer free()

	select {
	case <-stored:
	case <-ended:
	case <-time.After(time.Minute): // only a run that stores nothing before it waits gets here
		t.Fatal("the helper's report was not taken before the rerun alone")
	}
	if missed, _, _ := pass(plain, true, nil); !slices.Equal(missed, []string{"mul"}) {
		t.Errorf("not in the store while the rerun alone waits: %v; want only mul", missed)
	}
	if second {
		missed, lines, problem := pass(plain, false, func() {})
		if !slices.Equal(missed, []string{"mul"}) || !slices.Equal(lines, []int{2, 8}) || problem != "" {
			t.Errorf("second run of %v, survivors on lines %v, problem %q; want a run of [mul], lines [2 8], none", missed, lines, problem)
		}
	}
	select {
	case <-ended:
		t.Error("the first run ended before the other package gave up its slot")
	default:
	}

	free()

	if !slices.Equal(firstLines, []int{2, 8}) || firstProblem != "" {
		t.Errorf("first run: survivors on lines %v, problem %q; want lines [2 8], none", firstLines, firstProblem)
	}
	if missed, lines, _ := pass(plain, true, nil); len(missed) != 0 || !slices.Equal(lines, []int{2, 8}) {
		t.Errorf("after the first run: not in the store %v, stored survivors on lines %v; want none, lines [2 8]", missed, lines)
	}
}
