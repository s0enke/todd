package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// unrunnable is toy, whose units command cannot start.
type unrunnable struct{ toy.Toy }

func (unrunnable) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"/todd-no-such-command"}
}

// withSkipBase is a project whose skip base is its committed tree (#606).
func withSkipBase(t *testing.T) string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"more.toy":      "mul() {\n\techo $(($1 * $2))\n}\n",
	})
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	return root
}

func skipBaseConfig() runner.Config {
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	return c
}

var (
	subtracts  = map[string]string{"calc.toy": "add() {\n\techo $(($1 - $2))\n}\n"}
	addFails   = judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_add"}: false}}
	addPasses  = judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}
	wantBroken = "test_add passed before the edits to calc.toy, more.toy: if intended, change test_add first so it expects the new behaviour"
)

// editedSinceSkipBase changes calc.toy and more.toy on disk after the skip base.
func editedSinceSkipBase(t *testing.T, root string) {
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), subtracts["calc.toy"])
	fixture.WriteFile(t, filepath.Join(root, "more.toy"), "mul() {\n\techo $(($1 / $2))\n}\n")
}

// With no unit failing after the step, none broke since the skip base (#606).
func TestNothingBrokenSinceSkipBaseWhenAllPass(t *testing.T) {
	root := withSkipBase(t)

	if v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addPasses); ok {
		t.Errorf("got %+v; want none broken", v)
	}
}

// A run in the skip base's tree that cannot start is a todd-error (#606).
func TestSkipBaseRunThatCannotStartIsAToddError(t *testing.T) {
	root := withSkipBase(t)

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, unrunnable{}, skipBaseConfig(), root, subtracts, addFails)
	if !ok || v.Cause != "todd-error" {
		t.Errorf("got %+v, %v; want a todd-error", v, ok)
	}
}

// A skip base tree that cannot be copied is a todd-error (#606).
func TestSkipBaseTreeThatCannotBeCopiedIsAToddError(t *testing.T) {
	root := withSkipBase(t)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails)
	if !ok || v.Cause != "todd-error" {
		t.Errorf("got %+v, %v; want a todd-error", v, ok)
	}
}

// A unit that fails after the step and passed at the skip base is denied,
// naming each file edited since once, in order, the step's too (#606, Q119);
// its run at the skip base writes a metrics line.
func TestBrokenSinceSkipBaseNamesTheEdits(t *testing.T) {
	root := withSkipBase(t)
	editedSinceSkipBase(t, root)
	c := skipBaseConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, subtracts, addFails)

	if !ok || v.Cause != "breaks-passing-test" || v.Reason != wantBroken {
		t.Errorf("got %+v, %v; want breaks-passing-test: %s", v, ok, wantBroken)
	}
	if !loggedSkipBaseRun(t, c.Metrics, 1) {
		t.Error("no skip base run metrics line for 1 unit")
	}
}

// The deny names the step's own file among those edited since the skip base
// (#606).
func TestBrokenSinceSkipBaseNamesTheStepsFile(t *testing.T) {
	root := withSkipBase(t)
	fixture.WriteFile(t, filepath.Join(root, "more.toy"), "mul() {\n\techo $(($1 / $2))\n}\n")

	v, _ := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails)

	if v.Reason != wantBroken {
		t.Errorf("got %+v; want %s", v, wantBroken)
	}
}

// unitsSeen is toy, writing the package of each unit its units command
// runs to seen.
type unitsSeen struct {
	toy.Toy
	seen string
}

func (k unitsSeen) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	var pkgs []string
	for _, u := range units {
		pkgs = append(pkgs, u.Package)
	}
	_ = os.WriteFile(k.seen, []byte(strings.Join(pkgs, " ")), 0o644)
	return k.Toy.UnitsCommand(limit, units)
}

// A unit runs at the skip base in its own package (#606).
func TestSkipBaseRunsTheUnitInItsPackage(t *testing.T) {
	root := withSkipBase(t)
	k := unitsSeen{seen: filepath.Join(t.TempDir(), "seen")}

	brokenSinceSkipBase(runwire.Kept, git.Adapter{}, k, skipBaseConfig(), root, subtracts, addFails)

	if b, _ := os.ReadFile(k.seen); string(b) != "." {
		t.Errorf("ran units of packages %q; want .", b)
	}
}

// loggedSkipBaseRun says whether metrics has a skip base run line for units
// units.
func loggedSkipBaseRun(t *testing.T, metrics string, units float64) bool {
	f, err := os.Open(metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for d := json.NewDecoder(f); d.More(); {
		var r map[string]any
		if err := d.Decode(&r); err != nil {
			t.Fatal(err)
		}
		if r["msg"] == "skip base run" && r["units"] == units {
			return true
		}
	}
	return false
}

// A failing unit whose test changed since the skip base is no test broken
// (#606).
func TestChangedTestIsNotBrokenSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)
	files := map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"}

	if v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, files, addFails); ok {
		t.Errorf("got %+v; want none broken", v)
	}
}

// storedToy is toy with a toolchain fingerprint, so its runs are stored.
type storedToy struct{ toy.Toy }

func (storedToy) Fingerprint() []string { return []string{"echo", "toy"} }

// The results of the run at the skip base are stored under its tree (#606), so the
// tree as it is now has none of them.
func TestSkipBaseResultsAreStoredUnderSkipBase(t *testing.T) {
	root := withSkipBase(t)
	editedSinceSkipBase(t, root)
	c := skipBaseConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: storedToy{}, Root: root}
	if _, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, storedToy{}, c, root, subtracts, addFails); !ok {
		t.Fatal("test_add not broken since the skip base")
	}

	c.Outcomes = &runner.OutcomeCache{Lang: storedToy{}, Root: root}
	_, _, now, _, problem := runner.UnitsIn(git.Adapter{}, storedToy{}, c, root, nil, root, []lang.Unit{{Package: ".", Test: "test_add"}})
	if problem != "" || now[lang.UnitID{".", "test_add"}] {
		t.Errorf("test_add now: %v, %q; want it run and failing", now, problem)
	}
}

// A unit that a removal broke, having run the lines it deleted, is the
// removal's (#1000), no test broken since the skip base (#606).
func TestRemovalsUnitIsNotBrokenSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)
	removal := judge.State{Result: lang.Red, Units: addFails.Units, Deletion: true, RanDeleted: map[lang.UnitID]bool{{".", "test_add"}: true}}

	if v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, removal); ok {
		t.Errorf("got %+v; want none broken", v)
	}
}

// A unit that ran lines an edit changed, which is no removal, is judged
// since the skip base (#606).
func TestRanChangedLinesWithoutRemovalIsJudgedSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)
	edit := judge.State{Result: lang.Red, Units: addFails.Units, RanDeleted: map[lang.UnitID]bool{{".", "test_add"}: true}}

	if _, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, edit); !ok {
		t.Error("test_add not broken since the skip base")
	}
}

// A unit that a removal broke without running the lines it deleted is
// judged since the skip base (#606).
func TestRemovalBreakingAnotherUnitIsJudgedSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)
	removal := judge.State{Result: lang.Red, Units: addFails.Units, Deletion: true, RanDeleted: map[lang.UnitID]bool{}}

	if _, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, removal); !ok {
		t.Error("test_add not broken since the skip base")
	}
}

// A package whose tests a removal stops building is the removal's
// (#1000), no test broken since the skip base (#606).
func TestRemovalsUnbuiltPackageIsNotBrokenSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)
	removal := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", ""}: false}, Deletion: true, RanDeleted: map[lang.UnitID]bool{}}

	if v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, removal); ok {
		t.Errorf("got %+v; want none broken", v)
	}
}

// A unit that failed at the skip base too is no test broken since the skip base (#606).
func TestFailingAtSkipBaseIsNotBrokenSinceSkipBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      subtracts["calc.toy"],
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}

	if v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails); ok {
		t.Errorf("got %+v; want none broken", v)
	}
}

// A step that ended at its dirty run writes the skip base when there is none, and
// keeps its verdict (#606).
func TestSkippedStepWritesSkipBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": subtracts["calc.toy"]})
	amber := judge.Allowed("amber", judge.State{Result: lang.Amber, Cause: "compile-error"})

	got := sinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, judge.State{}, true, amber)

	if _, ok := base.SkipBase(root); got != amber || !ok {
		t.Errorf("got %+v, skip base %v; want the step's allow and a skip base", got, ok)
	}
}

// A step that ended at its dirty run and cannot write the skip base is a todd-error
// (#606): a later step would miss a test it broke.
func TestSkippedStepThatCannotWriteSkipBaseIsAToddError(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "cache")
	fixture.WriteFile(t, cache, "a file, not a dir")
	t.Setenv("XDG_CACHE_HOME", cache)
	root := fixture.Committed(t, map[string]string{"calc.toy": subtracts["calc.toy"]})
	amber := judge.Allowed("amber", judge.State{Result: lang.Amber, Cause: "compile-error"})

	if got := sinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, judge.State{}, true, amber); got.Cause != "todd-error" {
		t.Errorf("got %+v; want a todd-error", got)
	}
}

// A step that ended at its dirty run judges nothing since the skip base (#606): its
// tests did not run.
func TestSkippedStepJudgesNothingSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)
	amber := judge.Allowed("amber", addFails)

	if got := sinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails, true, amber); got != amber {
		t.Errorf("got %+v; want the step's allow", got)
	}
}

// An allowed step that ran its tests is denied for a test broken since the skip base
// (#606).
func TestAllowedStepDeniedForATestBrokenSinceSkipBase(t *testing.T) {
	root := withSkipBase(t)

	got := sinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails, false, judge.Allowed("red", addFails))

	if got.Cause != "breaks-passing-test" {
		t.Errorf("got %+v; want breaks-passing-test", got)
	}
}

// A step that is denied keeps its verdict and the skip base (#606).
func TestDeniedStepKeepsSkipBase(t *testing.T) {
	root := withSkipBase(t)
	denied := judge.Denied("weakened", "a test lost a mutant")

	got := sinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addFails, false, denied)

	if _, ok := base.SkipBase(root); got != denied || !ok {
		t.Errorf("got %+v, skip base %v; want the step's deny and the skip base kept", got, ok)
	}
}

// An allowed step that ran its tests and broke none drops the skip base (#606).
func TestCheckedStepDropsSkipBase(t *testing.T) {
	root := withSkipBase(t)
	allowed := judge.Allowed("green", addPasses)

	got := sinceSkipBase(runwire.Kept, git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, subtracts, addPasses, false, allowed)

	if _, ok := base.SkipBase(root); got != allowed || ok {
		t.Errorf("got %+v, skip base %v; want the step's allow and no skip base", got, ok)
	}
}
