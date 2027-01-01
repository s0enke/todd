package cached

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// outcomesOf is Outcomes over c with a run that gives ran and notes each
// question in asked. The key of a run has the limit 0s, its line has 10s.
func outcomesOf(c Check, ran testrun.OutcomeA, asked *[]testrun.OutcomeQ) Outcomes {
	argv := func(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
		words := []string{"test", limit(units).String()}
		for _, u := range units {
			words = append(words, u.Test)
		}
		return words
	}
	return Outcomes{
		Check: c,
		Run: func(q testrun.OutcomeQ) testrun.OutcomeA {
			*asked = append(*asked, q)
			return ran
		},
		Command: func(units []lang.Unit) outcomes.Command {
			return func(limit func([]lang.Unit) time.Duration) []string { return argv(limit, units) }
		},
		Argv: func(units []lang.Unit) []string {
			return argv(func([]lang.Unit) time.Duration { return 10 * time.Second }, units)
		},
	}
}

// Outcomes gives the stored outcome of a run of units, with its cause, also an
// amber one (Q74, #707). Stored runs nothing. Outcome runs what is not stored
// and keeps it. A confirmation run (Q89) takes no stored outcome, but keeps its
// own. Another root's tree (#1295) takes none and keeps none. A timeout is not
// kept, so the next question runs again. A hit logs a line; a miss logs one
// only if a run follows.
func TestOutcomesRunsOnlyWhatIsNotStored(t *testing.T) {
	t.Parallel()
	red := map[lang.UnitID]bool{{"p", "a"}: false}
	green := map[lang.UnitID]bool{{"p", "a"}: true}
	old := testrun.OutcomeA{Result: lang.Red, Units: red, Stored: true}
	amber := testrun.OutcomeA{Result: lang.Amber, Cause: "panic", Units: map[lang.UnitID]bool{}, Stored: true}
	ran := testrun.OutcomeA{Result: lang.Green, Units: green}
	timeout := testrun.OutcomeA{Result: lang.Amber, Cause: "timeout", Problem: "cut"}
	mutant := &lang.Mutant{File: "calc.toy", ID: "calc.toy:2"}
	confirm := func(c *Check, _ *testrun.OutcomeQ) { c.Confirm = true }
	other := func(_ *Check, q *testrun.OutcomeQ) { q.Root = "/other" }
	ofMutant := func(_ *Check, q *testrun.OutcomeQ) { q.Mutant = mutant }
	noStore := func(c *Check, _ *testrun.OutcomeQ) { c.Store = nil }
	const (
		hit        = "stored run [argv [test 10s a] own_clone 1]"
		miss       = "store miss [store units run argv [test 10s a]]"
		mutantHit  = "store hit [store mutant file calc.toy mutant calc.toy:2 own_clone 1]"
		mutantMiss = "store miss [store mutant file calc.toy mutant calc.toy:2]"
	)
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.OutcomeQ)
		stored *testrun.OutcomeA
		run    testrun.OutcomeA
		lookup testrun.OutcomeA // the answer of Stored
		want   testrun.OutcomeA // the answer of Outcome
		runs   int
		after  testrun.OutcomeA // what a later check finds
		looked []string         // the lines of Stored
		lines  []string         // the lines of Outcome
	}{
		{"stored", nil, &old, ran, old, old, 0, old, []string{hit}, []string{hit}},
		{"an amber run stored", nil, &amber, ran, amber, amber, 0, amber, []string{hit}, []string{hit}},
		{"not stored", nil, nil, ran, testrun.OutcomeA{}, ran, 1, ran, nil, []string{miss}},
		{"a timeout", nil, nil, timeout, testrun.OutcomeA{}, timeout, 1, testrun.OutcomeA{}, nil, []string{miss}},
		{"a confirmation run", confirm, &old, ran, testrun.OutcomeA{}, ran, 1, ran, nil, nil},
		{"another root", other, &old, ran, testrun.OutcomeA{}, ran, 1, old, nil, nil},
		{"another root, not stored", other, nil, ran, testrun.OutcomeA{}, ran, 1, testrun.OutcomeA{}, nil, nil},
		{"no store", noStore, &old, ran, testrun.OutcomeA{}, ran, 1, old, nil, nil},
		{"a mutant, stored", ofMutant, &old, ran, old, old, 0, old, []string{mutantHit}, []string{mutantHit}},
		{"a mutant, not stored", ofMutant, nil, ran, testrun.OutcomeA{}, ran, 1, ran, nil, []string{mutantMiss}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			store, key := c.Store(), argv("test", "0s", "a")
			q := testrun.OutcomeQ{Root: c.Root, Files: map[string]string{"calc.toy": "sub\n"}, Units: unitsOf("p", "a")}
			if tc.stored != nil {
				store.Put(q.Files, key, outcomes.Outcome{Result: tc.stored.Result, Cause: tc.stored.Cause, Units: tc.stored.Units})
			}
			if tc.change != nil {
				tc.change(&c, &q)
			}
			var asked []testrun.OutcomeQ
			o := outcomesOf(c, tc.run, &asked)

			if got := o.Stored(q); !reflect.DeepEqual(got, tc.lookup) || len(asked) > 0 {
				t.Errorf("Stored gives %+v after %d runs; want %+v and no run", got, len(asked), tc.lookup)
			}
			if !reflect.DeepEqual(*lines, tc.looked) {
				t.Errorf("lines of Stored %q; want %q", *lines, tc.looked)
			}
			*lines = nil
			if got := o.Outcome(q); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Outcome gives %+v; want %+v", got, tc.want)
			}
			if !reflect.DeepEqual(*lines, tc.lines) {
				t.Errorf("lines of Outcome %q; want %q", *lines, tc.lines)
			}

			if len(asked) != tc.runs || tc.runs == 1 && !reflect.DeepEqual(asked[0], q) {
				t.Errorf("ran %+v; want %d runs of %+v", asked, tc.runs, q)
			}
			after, ok := store.Get(q.Files, key)
			if got := (testrun.OutcomeA{Result: after.Result, Cause: after.Cause, Units: after.Units}); ok != (tc.after.Units != nil) || ok && !reflect.DeepEqual(got, testrun.OutcomeA{Result: tc.after.Result, Cause: tc.after.Cause, Units: tc.after.Units}) {
				t.Errorf("stored %+v, %v; want %+v", got, ok, tc.after)
			}
		})
	}
}

// The port is what the callers see.
var _ testrun.Outcomes = Outcomes{}
