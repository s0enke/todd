package runner

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// seenRuns is timedToy whose units run passes each unit asked for and notes
// in log the dir it ran in, what calc.toy holds there and the units. Its
// fingerprint lets a check store its runs.
type seenRuns struct {
	timedToy
	log string
}

func (s seenRuns) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	limit(units)
	argv := []string{"sh", "-c", `{ pwd -P; cat calc.toy; echo "$*"; } >> "$0"; for t; do echo "pass $t"; done; echo "package . pass 5"`, s.log}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (seenRuns) Fingerprint() []string { return []string{"echo", "seen"} }

// The port as todd wires it, with toy's own test run: the first question
// about a test runs it in a shadow copy and stores its result, and the next
// one takes that. It then makes no shadow copy: it needs no temporary
// directory, which a run cannot do without. A confirmation run (Q89) and
// another root's tree (#1295) take nothing.
func TestResultsTakesAStoredResultWithoutAShadowCopy(t *testing.T) {
	files := map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	}
	root, other := fixture.Committed(t, files), fixture.Committed(t, files)
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: toytest.LookedUp{}, Root: root}
	q := testrun.UnitsQ{Root: root, Units: []lang.Unit{{Package: ".", Test: "test_add"}}}
	want := testrun.UnitsA{Result: lang.Green, Results: map[lang.UnitID]bool{{".", "test_add"}: true}}

	if got := Results(git.Adapter{}, toytest.LookedUp{}, c).Units(q); !reflect.DeepEqual(got, want) {
		t.Fatalf("the run's answer %+v, want %+v", got, want)
	}
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing")) // no shadow copy from here on
	if got := Results(git.Adapter{}, toytest.LookedUp{}, c).Units(q); !reflect.DeepEqual(got, want) {
		t.Errorf("the stored answer %+v, want %+v", got, want)
	}

	const noCopy = "todd could not copy the project"
	confirm := c
	confirm.Confirm = true
	if got := Results(git.Adapter{}, toytest.LookedUp{}, confirm).Units(q); !strings.HasPrefix(got.Problem, noCopy) {
		t.Errorf("a confirmation run's answer %+v, want a run, which finds no place for its copy", got)
	}
	q.Root = other
	if got := Results(git.Adapter{}, toytest.LookedUp{}, c).Units(q); !strings.HasPrefix(got.Problem, noCopy) {
		t.Errorf("another root's answer %+v, want a run, which finds no place for its copy", got)
	}
}

// seenRun asks the port, outside a check, for the units a and first of a tree
// with calc.toy edited, in the caller's copy dir if it is set. It gives the
// dir of the one run, which must have seen content in calc.toy, and the
// package times.
func seenRun(t *testing.T, dir, content string) (ranIn string, times []domainevent.PackageTimed) {
	t.Helper()
	l := seenRuns{log: filepath.Join(t.TempDir(), "log")}
	c := LoadConfig()
	c.UnitTimeout = time.Minute
	var heard domaineventtest.Memory
	c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

	a := Results(git.Adapter{}, l, c).Units(testrun.UnitsQ{
		Root:  fixture.Committed(t, map[string]string{"calc.toy": "of the root\n"}),
		Files: map[string]string{"calc.toy": "of the edit\n"},
		Units: []lang.Unit{{Package: ".", Test: "a", Elapsed: time.Second}},
		First: []lang.Unit{{Package: "q", Test: "first"}},
		Dir:   dir,
	})

	if a.Problem != "" || a.Result != lang.Green {
		t.Fatalf("answer %+v, want a green run", a)
	}
	ran := toytest.AskedLines(t, l.log)
	if len(ran) != 3 || ran[1] != content || ran[2] != "a first" {
		t.Fatalf("ran %q; want one run of a and first with %q", ran, content)
	}
	return ran[0], eventsOf[domainevent.PackageTimed](&heard)
}

// Outside a check nothing is stored: a question runs in a shadow copy of its
// own with the files set, which it removes, and logs the package times (#515).
func TestResultsRunsInACopyOfTheTree(t *testing.T) {
	ranIn, times := seenRun(t, "", "of the edit")

	if _, err := os.Stat(ranIn); !os.IsNotExist(err) {
		t.Errorf("its copy %s is still there (%v)", ranIn, err)
	}
	if len(times) != 1 || times[0].ExpectedMs != int64(1000) || times[0].Limit != time.Minute {
		t.Errorf("package times %+v, want one with 1000 ms expected and the limit 1m0s", times)
	}
}

// A question that brings its copy runs there, leaves it to the caller, and
// logs no package times.
func TestResultsRunsInTheCallersCopy(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "calc.toy"), []byte("of the copy\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ranIn, times := seenRun(t, dir, "of the copy")

	if _, err := os.Stat(ranIn); err != nil || ranIn != dir {
		t.Errorf("ran in %s (%v), want in %s, which stays", ranIn, err, dir)
	}
	if len(times) != 0 {
		t.Errorf("package times %+v, want none", times)
	}
}
