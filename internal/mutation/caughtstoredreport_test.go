package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// caughtStoreConfig is a config with pass one on, a store of its own and
// metrics, for Caught's checks on one store (#1096).
func caughtStoreConfig(t *testing.T) runner.Config {
	c := runner.LoadConfig()
	c.PassOne, c.TestTimeout, c.Cache = true, 60*time.Second, t.TempDir()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	return c
}

// caughtStoreHits are the store hits of Caught's pass-one reports in c's
// metrics.
func caughtStoreHits(t *testing.T, c runner.Config) []map[string]any {
	var hits []map[string]any
	for _, line := range metricsNamed(t, c.Metrics, "store hit") {
		if line["store"] == "pass one caught" {
			hits = append(hits, line)
		}
	}
	return hits
}

// caughtReportHits are the store hits of Caught's pass-one reports that heard
// has (#1880).
func caughtReportHits(heard *domaineventtest.Memory) []domainevent.StoreHitOfPackage {
	return slices.DeleteFunc(eventsOf[domainevent.StoreHitOfPackage](heard), func(hit domainevent.StoreHitOfPackage) bool {
		return hit.Store != "pass one caught"
	})
}

// A retry of a check gives Caught's pass one a head start (#1096): the
// helper's report is stored once it reads with no open timeout, so the same
// Caught on the same store runs no second helper run and decides as the
// first did. The timing run measures the limit anew each time; the key holds
// none. m1's own run against test_weak would survive and m2's against
// test_add would be caught: the stored report decides both.
func TestCaughtStoresHelperReport(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	var heard domaineventtest.Memory
	c.Events = &heard
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	of := func(m lang.Mutant) []lang.Unit { return units[m.ID] }
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}
	l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")

	for i := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} // a new check on the same store
		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, map[string]string{"notes.txt": "edited\n"}, mutants, of)
		if problem != "" || !slices.Equal(got, []bool{true, false}) {
			t.Fatalf("check %d: caught %v, problem %q; want [true false] from the report", i+1, got, problem)
		}
	}

	if len(*l.runs) != 1 {
		t.Errorf("%d helper runs; want 1, the second check's from the store", len(*l.runs))
	}
	if hits := caughtReportHits(&heard); len(hits) != 1 || hits[0].Package != "." {
		t.Errorf("store hits %v; want one of package .", hits)
	}
}

// A report whose run changed, another mutant or other tests for one, is
// another key (#1096): the second check runs its own helper run.
func TestCaughtStoredReportKey(t *testing.T) {
	root := caughtInRoot(t)
	weak, add := []lang.Unit{{Package: ".", Test: "test_weak"}}, []lang.Unit{{Package: ".", Test: "test_add"}}
	for _, tc := range []struct {
		name   string
		second []lang.Mutant
		units  map[string][]lang.Unit
	}{
		{"other tests", []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, map[string][]lang.Unit{"m1": add, "m2": add}},
		{"other mutant", []lang.Mutant{caughtInMutant("m3"), caughtInMutant("m2")}, map[string][]lang.Unit{"m3": weak, "m2": add}},
	} {
		c := caughtStoreConfig(t)
		l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")
		first := map[string][]lang.Unit{"m1": weak, "m2": add}
		for _, run := range []struct {
			mutants []lang.Mutant
			units   map[string][]lang.Unit
		}{{[]lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, first}, {tc.second, tc.units}} {
			c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
			if _, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, run.mutants, func(m lang.Mutant) []lang.Unit { return run.units[m.ID] }); problem != "" {
				t.Fatalf("%s: problem %q", tc.name, problem)
			}
		}

		if len(*l.runs) != 2 {
			t.Errorf("%s: %d helper runs; want 2, no store hit for another run", tc.name, len(*l.runs))
		}
	}
}

// unconfirmedPassOne is caughtPassOne that is a lang.Unconfirmer: its
// reports' "u <id>" lines are unconfirmed mutants, a timeout not yet
// confirmed (#754).
type unconfirmedPassOne struct{ caughtPassOne }

func (unconfirmedPassOne) ParseUnconfirmed(b []byte) ([]lang.Mutant, error) {
	return statusIDs(b, "u"), nil
}

// A report with an open timeout is not stored (#1096): the next check runs
// the helper again. A report of the same adapter with none is stored. The
// report names m1 unconfirmed beside its kill, a shortcut of the fake, so
// that no mutant falls to an own run the store would keep and leave out of
// the second helper run.
func TestCaughtStoresNoReportWithOpenTimeout(t *testing.T) {
	root := caughtInRoot(t)
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	for _, tc := range []struct {
		script string
		runs   int
	}{
		{"printf 'k m1\\nu m1\\ns m2\\n' > report", 2},
		{"printf 'k m1\\ns m2\\n' > report", 1},
	} {
		c := caughtStoreConfig(t)
		l := unconfirmedPassOne{newCaughtPassOne(tc.script)}

		for i := range 2 {
			c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
			if _, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] }); problem != "" {
				t.Fatalf("%s: check %d: problem %q", tc.script, i+1, problem)
			}
		}

		if len(*l.runs) != tc.runs {
			t.Errorf("%s: %d helper runs; want %d: a report with an open timeout stores none", tc.script, len(*l.runs), tc.runs)
		}
	}
}

// Caught stores its helper's report only for the check's own root (#1096),
// as a mutant's run (#1295): a run in another tree, such as the last
// green's copy, is no key of the check's store.
func TestCaughtStoresNoReportOffRoot(t *testing.T) {
	root, checked := caughtInRoot(t), caughtInRoot(t)
	c := caughtStoreConfig(t)
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")

	for i := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: checked}
		if _, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] }); problem != "" {
			t.Fatalf("check %d: problem %q", i+1, problem)
		}
	}

	if len(*l.runs) != 2 {
		t.Errorf("%d helper runs; want 2, none stored for another root", len(*l.runs))
	}
}

// A stored report keeps the mutants its type check removed (#1169): m2 is
// caught on the second check too, without its own run, against test_weak,
// which would leave it alive.
func TestCaughtStoredReportKeepsRemoved(t *testing.T) {
	root := caughtInRoot(t)
	c := caughtStoreConfig(t)
	weak := []lang.Unit{{Package: ".", Test: "test_weak"}}
	l := removedPassOne{newCaughtPassOne("printf 'k m1\\n' > report")}

	for i := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m2"), caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return weak })
		if problem != "" || !slices.Equal(got, []bool{true, true}) {
			t.Errorf("check %d: caught %v, problem %q; want [true true], m2 caught as removed", i+1, got, problem)
		}
	}

	if len(*l.runs) != 1 {
		t.Errorf("%d helper runs; want 1", len(*l.runs))
	}
}
