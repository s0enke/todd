package base

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The map is behind its record if it holds another version of one of the
// record's test files, a helper file included, or none (#1197): the first by
// name is given. A production file is Stale's, and a file the record does
// not have says nothing.
func TestGreenMapBehind(t *testing.T) {
	const helper = "check() {\n\t:\n}\n"
	green := map[string]string{"calc.toy": add, "calc_test.toy": tested, "helper_test.toy": helper}
	for _, tc := range []struct {
		name   string
		mapped map[string]string
		want   string
	}{
		{"the record's versions", green, ""},
		{"a test file at another version", map[string]string{"calc.toy": add, "calc_test.toy": "# older\n" + tested, "helper_test.toy": helper}, "calc_test.toy"},
		{"a helper file at another version", map[string]string{"calc.toy": add, "calc_test.toy": tested, "helper_test.toy": "# older\n" + helper}, "helper_test.toy"},
		{"a test file new since the map", map[string]string{"calc.toy": add, "calc_test.toy": tested}, "helper_test.toy"},
		{"two of them", map[string]string{"calc.toy": add}, "calc_test.toy"},
		{"a production file at another version", map[string]string{"calc.toy": mul, "calc_test.toy": tested, "helper_test.toy": helper}, ""},
		{"a test file the record does not have", map[string]string{"calc.toy": add, "calc_test.toy": tested, "helper_test.toy": helper, "z_test.toy": tested}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := greenMapOf(t, green, tc.mapped, nil).Behind(); got != tc.want {
				t.Errorf("Behind = %q, want %q", got, tc.want)
			}
		})
	}
}

// No map is not behind (Held says so), nor is one against a base that is no
// record: such a base does not list its files (#1197).
func TestGreenMapBehindNeedsAMapAndARecord(t *testing.T) {
	record, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc_test.toy": tested}, Step{})
	if f := (GreenMap{l: toy.Toy{}, since: record}).Behind(); f != "" {
		t.Errorf("no map is behind in %s, want not", f)
	}
	if f := (GreenMap{held: true, l: toy.Toy{}, since: cycle.Rev("HEAD")}).Behind(); f != "" {
		t.Errorf("a map against HEAD is behind in %s, want not", f)
	}
}

// saveOlderTestMap saves a map of root that holds an older calc_test.toy
// than the record's.
func saveOlderTestMap(t *testing.T, root string) {
	t.Helper()
	r, _ := Load(root)
	m := covermap.Taken{Tree: covermap.Tree{Files: map[string]string{
		"calc.toy": r.Files["calc.toy"], "calc_test.toy": covermap.FileHash([]byte("# older\n")),
	}}}
	if err := runwire.Kept.SaveLastGreen(root, m); err != nil {
		t.Fatal(err)
	}
}

// A map behind its record is mapped again at the last green, and is in step
// after it (#1197). One event names the file and the run's time.
func TestMapInStepMapsABehindMapAgain(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	saveOlderTestMap(t, root)
	r, _ := Load(root)
	c := runner.LoadConfig()
	var heard domaineventtest.Memory
	c.Events = &heard

	m, problem := MapInStep(runwire.Kept, repo, toy.Toy{}, c, root, r)

	if problem != "" || m.Behind() != "" || !m.Held() {
		t.Errorf("problem %q, behind in %q, held %v; want none, in step, held", problem, m.Behind(), m.Held())
	}
	if len(m.Map.Units) == 0 {
		t.Error("the map has no unit, want test_add's")
	}
	if got := mapsBehind(&heard); len(got) != 1 || got[0].File != "calc_test.toy" || got[0].Took <= 0 {
		t.Errorf("events %+v, want one with calc_test.toy and the time of the run", got)
	}
}

// A map in step is given as it is: no run, no event (#1197).
func TestMapInStepRunsNothingInStep(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	r, _ := Load(root)
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{Tree: covermap.Tree{Files: r.Files}}); err != nil {
		t.Fatal(err)
	}
	c := runner.LoadConfig()
	var heard domaineventtest.Memory
	c.Events = &heard

	m, problem := MapInStep(runwire.Kept, repo, toy.Toy{}, c, root, r)

	if problem != "" || !m.Held() || len(m.Map.Units) != 0 {
		t.Errorf("problem %q, held %v, units %v; want none, the saved map, which has no unit", problem, m.Held(), m.Map.Units)
	}
	if got := mapsBehind(&heard); len(got) != 0 {
		t.Errorf("events %+v, want none", got)
	}
}

// unitsFail is toy whose coverage map run fails.
type unitsFail struct{ toy.Toy }

func (unitsFail) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

// A run with a problem gives the problem (#1197).
func TestMapInStepGivesTheRunsProblem(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	saveOlderTestMap(t, root)
	r, _ := Load(root)

	if _, problem := MapInStep(runwire.Kept, repo, unitsFail{}, runner.LoadConfig(), root, r); problem == "" {
		t.Error("no problem, want the run's")
	}
}
