package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Pass two emits one domain event for each mutant that it ran: where the
// mutant is, how many units it met, and the unit that detected it, or that
// none did (#1873). A mutant that no unit reaches did not run: no event.
func TestPassTwoEmitsAnEventForEachMutantItRan(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\tsub 5 3\n}\n",
	})
	cov := lang.CoverageMap{
		Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
		},
		Packages: map[string]string{".": "."},
	}
	mutants := []lang.Mutant{
		{ID: "m2", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"},
		{ID: "m5", File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"},
		{ID: "m8", File: "calc.toy", Line: 8, Mutator: "statement/remove", Diff: "@@ -8 +8 @@\n-\techo $(($1 * $2))\n+:\n"},
	}
	var heard domaineventtest.Memory
	c := runner.LoadConfig()
	c.Events = &heard

	if _, _, problem := DetectedIn(git.Adapter{}, toy.Toy{}, c, root, map[string]string{}, mutants, cov); problem != "" {
		t.Fatal(problem)
	}

	var got []domainevent.Event
	for _, e := range heard.Events() {
		ran, ok := e.(domainevent.MutantNeededPassTwo)
		if !ok {
			continue // an event of the runner: a tool run
		}
		if ran.Took <= 0 {
			t.Errorf("%s took %v, want more than 0: a run takes time", ran.ID, ran.Took)
		}
		ran.Took = 0 // another time in each run
		got = append(got, ran)
	}
	want := []domainevent.Event{
		domainevent.MutantNeededPassTwo{File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "m2", Units: 1, Package: ".", Test: "test_add"},
		domainevent.MutantNeededPassTwo{File: "calc.toy", Line: 5, Mutator: "statement/remove", ID: "m5", Units: 1, Survived: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("events %+v, want %+v", got, want)
	}
}
