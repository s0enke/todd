package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
)

// wholeKeyed is a toy whose runs of units fail and have their limit in the
// argv, as go test has it.
type wholeKeyed struct{ fingerprinted }

func (wholeKeyed) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return []string{"sh", "-c", "echo fail test_add", "every", limit(units).String()}
}

func (wholeKeyed) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return []string{"sh", "-c", "echo fail test_add", "first failure", limit(units).String()}
}

// wholeKeyUnits are the mapped tests of a mutant in TestMutantRunKey.
func wholeKeyUnits(lang.Mutant) []lang.Unit {
	return []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Millisecond, CPU: time.Millisecond}}
}

// wholeKeyMutated is calc.toy of caughtInRoot with caughtInMutant in it.
const wholeKeyMutated = "add() {\n:\n}\n"

// wholeKeyArgv is the key of the run of a mutant, beside the tree.
func wholeKeyArgv(func([]lang.Unit) time.Duration) []string {
	return []string{"sh", "-c", "echo fail test_add", "first failure", "0s"}
}

// The key of the run of a mutant is a contract with the stores on disk
// (#1595): the outcome that Caught stored is found under the mutated tree and
// the argv as they are spelled here, by another check. No limit is part of it
// (Q84).
func TestMutantRunKey(t *testing.T) {
	root, l, c := caughtInRoot(t), wholeKeyed{}, caughtStoreConfig(t)
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	if _, problem := Caught(git.Adapter{}, l, c, nil, root, nil, []lang.Mutant{caughtInMutant("calc.toy:2")}, wholeKeyUnits); problem != "" {
		t.Fatal(problem)
	}

	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // another check
	o, ok := c.Outcomes.Start(git.Adapter{}, c).Get(map[string]string{"calc.toy": wholeKeyMutated}, wholeKeyArgv)

	if !ok || o.Result != lang.Red {
		t.Errorf("got %v, stored %v; want the red run of the mutant", o, ok)
	}
}

// A mutant in the tree of another root takes no verdict from the store of the
// check (#1295): the store says that it survived, its run there catches it.
func TestMutantRunOffRootTakesNoStoredVerdict(t *testing.T) {
	root, other, l, c := caughtInRoot(t), caughtInRoot(t), wholeKeyed{}, caughtStoreConfig(t)
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(git.Adapter{}, c).Put(map[string]string{"calc.toy": wholeKeyMutated}, wholeKeyArgv, outcomes.Outcome{Result: lang.Green})

	for _, tc := range []struct {
		name, in string
		want     bool
	}{
		{"root of the check", root, false},
		{"another root", other, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caught, problem := Caught(git.Adapter{}, l, c, nil, tc.in, nil, []lang.Mutant{caughtInMutant("calc.toy:2")}, wholeKeyUnits)

			if problem != "" || len(caught) != 1 || caught[0] != tc.want {
				t.Errorf("caught %v, problem %q; want %v", caught, problem, tc.want)
			}
		})
	}
}
