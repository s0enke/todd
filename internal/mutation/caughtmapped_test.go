package mutation

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// mappedPassOne is spanPassOne that records in events, in their order, its
// timing runs ("timing"), its helper runs ("shared") and the mutants' own runs
// ("own"), with the wall limit of each package's helper run and of each own
// run (#2058).
type mappedPassOne struct {
	spanPassOne
	events *[]string
	limits map[string]time.Duration
	own    *[]time.Duration
}

func newMappedPassOne(scripts map[string]string) mappedPassOne {
	return mappedPassOne{newSpanPassOne(scripts), &[]string{}, map[string]time.Duration{}, &[]time.Duration{}}
}

func (p mappedPassOne) event(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	*p.events = append(*p.events, name)
}

func (p mappedPassOne) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	p.event("timing")
	return p.Toy.UnitsCommand(limit, units)
}

// FirstFailureCommand is a mutant's own run; a store key's has no limit.
func (p mappedPassOne) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	if d := limit(units); d > 0 {
		p.event("own")
		p.mu.Lock()
		*p.own = append(*p.own, d)
		p.mu.Unlock()
	}
	return p.Toy.UnitsCommand(limit, units)
}

func (p mappedPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return mappedPassOneRun{spanPassOneRun{p.spanPassOne, run}, p}
}

// mappedPassOneRun is mappedPassOne's helper run of one PassOneRun.
type mappedPassOneRun struct {
	spanPassOneRun
	of mappedPassOne
}

func (r mappedPassOneRun) Mutation(pkg string, funcs []string) ([]string, string) {
	r.of.event("shared")
	r.of.limits[pkg] = r.run.Limit
	return r.spanPassOneRun.Mutation(pkg, funcs)
}

// mappedUnit is the unit of test in pkg that passed in the map, in sec
// seconds and one second of CPU time.
func mappedUnit(pkg, test string, sec int) lang.Unit {
	return lang.Unit{Package: pkg, Test: test, Elapsed: time.Duration(sec) * time.Second, CPU: time.Second}
}

// With each test green and timed in the map, Caught has no timing run
// (#2058): the helper runs settle the mutants, each package's at Q84's limit
// for the map times of its own tests, each test once. The units of a mutant
// that an earlier package caught count too, as for the CPU limit (#238).
func TestCaughtTakesGreenAndLimitsFromTheMap(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.PassOne = true
	units := map[string][]lang.Unit{
		"m1": {mappedUnit("a", "test_weak", 20), mappedUnit("b", "test_weak", 100), mappedUnit("b", "test_add", 200)},
		"m2": {mappedUnit("a", "test_weak", 20), mappedUnit("b", "test_add", 200)},
	}
	l := newMappedPassOne(map[string]string{"a": "printf 'k m1\\ns m2\\n' > report", "b": "printf 's m2\\n' > report"})

	got, problem := Caught(git.Adapter{}, l, c, map[string]string{"a": "a", "b": "b"}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

	if problem != "" || !slices.Equal(got, []bool{true, false}) || !slices.Equal(*l.events, []string{"shared", "shared"}) {
		t.Errorf("caught %v, problem %q, runs %v; want [true false] from two shared runs alone", got, problem, *l.events)
	}
	if want := map[string]time.Duration{"a": 50 * time.Second, "b": 610 * time.Second}; !maps.Equal(l.limits, want) {
		t.Errorf("limits %v; want %v", l.limits, want)
	}
}

// A test that failed in the map, or has no time or no CPU time there, does
// not prove the set (#2058): the timing run goes first, as does that of a
// confirmation run (Q89), and the shared runs take its limit. The package of
// a test without a CPU time has no shared run (#1791), the other one does.
func TestCaughtTimesFirstWithoutProofInTheMap(t *testing.T) {
	root := caughtInRoot(t)
	proven := mappedUnit(".", "test_add", 100)
	failed, noTime, noCPU := mappedUnit(".", "test_weak", 100), mappedUnit(".", "test_weak", 0), mappedUnit("other", "test_weak", 100)
	failed.Failed, noCPU.CPU = true, 0
	for _, tc := range []struct {
		name    string
		unit    lang.Unit
		confirm bool
	}{
		{"failed", failed, false},
		{"no time", noTime, false},
		{"no CPU time", noCPU, false},
		{"confirmation run", mappedUnit(".", "test_weak", 100), true},
	} {
		c := runner.LoadConfig()
		c.PassOne, c.Confirm = true, tc.confirm
		l := newMappedPassOne(map[string]string{".": "printf 'k m1\\n' > report"})

		got, problem := Caught(git.Adapter{}, l, c, map[string]string{".": ".", "other": "other"}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return []lang.Unit{proven, tc.unit} })

		if want := []string{"timing", "shared"}; problem != "" || !slices.Equal(got, []bool{true}) || !slices.Equal(*l.events, want) {
			t.Errorf("%s: caught %v, problem %q, runs %v; want [true] from %v", tc.name, got, problem, *l.events, want)
		}
		if d := l.limits["."]; d >= 100*time.Second {
			t.Errorf("%s: shared run at %v; want the short timing run's limit", tc.name, d)
		}
	}
}

// Green tests in the map start no pass one that is off, or that the language
// does not have (#2058): each mutant has its own run, after a timing run.
func TestCaughtMappedWithoutPassOne(t *testing.T) {
	root := caughtInRoot(t)
	packages := map[string]string{".": "."}
	of := func(lang.Mutant) []lang.Unit { return []lang.Unit{mappedUnit(".", "test_add", 100)} }
	c := runner.LoadConfig()
	c.PassOne = false
	l := newMappedPassOne(map[string]string{".": "printf 's m1\\n' > report"})

	got, problem := Caught(git.Adapter{}, l, c, packages, root, nil, []lang.Mutant{caughtInMutant("m1")}, of)

	if want := []string{"timing", "own"}; problem != "" || !slices.Equal(got, []bool{true}) || !slices.Equal(*l.events, want) {
		t.Errorf("off: caught %v, problem %q, runs %v; want [true] from %v", got, problem, *l.events, want)
	}
	c.PassOne = true
	if got, problem := Caught(git.Adapter{}, toy.Toy{}, c, packages, root, nil, []lang.Mutant{caughtInMutant("m1")}, of); problem != "" || !slices.Equal(got, []bool{true}) {
		t.Errorf("no helper: caught %v, problem %q; want [true]", got, problem)
	}
}

// A mutant that the shared runs leave open gets its own run after one timing
// run, at that run's limit (#2058, Q136): m1's report names it survived, m2 is
// not named.
func TestCaughtTimesOnlyForAnOwnRun(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.PassOne, c.TestTimeout = true, time.Hour
	l := newMappedPassOne(map[string]string{".": "printf 's m1\\n' > report"})

	got, problem := Caught(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(lang.Mutant) []lang.Unit { return []lang.Unit{mappedUnit(".", "test_add", 100)} })

	if problem != "" || !slices.Equal(got, []bool{false, true}) || !slices.Equal(*l.events, []string{"shared", "timing", "own"}) {
		t.Errorf("caught %v, problem %q, runs %v; want [false true] from a shared, a timing and an own run", got, problem, *l.events)
	}
	if len(*l.own) != 1 || (*l.own)[0] >= 100*time.Second {
		t.Errorf("own runs at %v; want one, at the short timing run's limit", *l.own)
	}
}

// A mutant with an empty set of units, as a declaration that no passing test
// reaches, has a run of its own without a test: no timing run goes before it
// (#2058). One with nil units runs all tests, so it has a timing run first;
// its own run is the plain test command, which is no event.
func TestCaughtTimesNoMutantWithoutUnits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		units []lang.Unit
		want  bool
		runs  []string
	}{
		{"empty", []lang.Unit{}, false, []string{"shared", "own"}},
		{"nil", nil, true, []string{"shared", "timing"}},
	} {
		root := caughtInRoot(t)
		c := runner.LoadConfig()
		c.PassOne, c.TestTimeout = true, time.Hour
		l := newMappedPassOne(map[string]string{".": "printf 'k m1\\n' > report"})
		units := map[string][]lang.Unit{"m1": {mappedUnit(".", "test_add", 100)}, "m2": tc.units}

		got, problem := Caught(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

		if problem != "" || !slices.Equal(got, []bool{true, tc.want}) || !slices.Equal(*l.events, tc.runs) {
			t.Errorf("%s: caught %v, problem %q, runs %v; want [true %v] from %v", tc.name, got, problem, *l.events, tc.want, tc.runs)
		}
	}
}

// A mutant whose own run the check's store has needs no run, so no timing run
// either (#2058). The store of another root answers no own run (#1295): the
// mutant then joins pass one, with the same verdict (#1595).
func TestCaughtTimesNoStoredOwnRun(t *testing.T) {
	for _, tc := range []struct {
		name  string
		other bool // the second check runs in another root than the store's
		want  []string
	}{
		{"own root", false, nil},
		{"another root", true, []string{"shared"}},
	} {
		checked := caughtInRoot(t)
		root := checked
		if tc.other {
			root = caughtInRoot(t)
		}
		c := caughtStoreConfig(t)
		l := newMappedPassOne(map[string]string{".": "printf 'k m1\\n' > report"})
		of := func(lang.Mutant) []lang.Unit { return []lang.Unit{mappedUnit(".", "test_add", 100)} }
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: checked}
		if _, problem := Caught(git.Adapter{}, l, c, nil, checked, nil, []lang.Mutant{caughtInMutant("m1")}, of); problem != "" {
			t.Fatalf("%s: storing check: problem %q", tc.name, problem)
		}
		*l.events = nil
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: checked} // a new check on the same store

		got, problem := Caught(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, of)

		if problem != "" || !slices.Equal(got, []bool{true}) || !slices.Equal(*l.events, tc.want) {
			t.Errorf("%s: caught %v, problem %q, runs %v; want [true] from %v", tc.name, got, problem, *l.events, tc.want)
		}
	}
}
