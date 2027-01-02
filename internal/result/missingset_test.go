package result

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// tableToy is pinned whose coverage run prints cov and notes the units it is
// asked for.
type tableToy struct {
	pinned
	cov   string
	asked *[]string
}

func (k tableToy) Units(_ time.Duration, units []lang.Unit) *lang.Analysis {
	for _, u := range units {
		*k.asked = append(*k.asked, u.Test)
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", k.cov}}
}

// mapSave is what the event of a proven map says of the save.
type mapSave struct {
	Why     string
	Saved   bool
	Missing int
}

// lastSave is the save of the last proven map that heard has.
func lastSave(heard *domaineventtest.Memory) (last mapSave) {
	for _, e := range eventsOf[domainevent.ProvenMapDecided](heard) {
		last = mapSave{Why: e.Why, Saved: e.Saved, Missing: e.Missing}
	}
	return last
}

// A run that has no result for a data set still saves its proven map, which
// notes the data set as missing (#2060, Q140): the next check runs the data
// set's whole table and the affected tests, and no other. The note goes on
// from map to map until the data set reports or its test is gone. A
// top-level test without any result saves no map.
func TestLaterChecksRunTheTableOfAMissingDataSet(t *testing.T) {
	const tests = "test_add() {\n\t:\n}\ntest_zero() {\n\t:\n}\n"
	const table = "test_tab() {\n\t:\n}\n"
	calc := map[string]string{"calc.toy": toySwap}
	zero := map[string]string{"calc.toy": toySwap, "zero.toy": "zero() {\n\techo 1\n}\n"}
	noTable := map[string]string{"calc.toy": toySwap, "zero.toy": "zero() {\n\techo 1\n}\n", "calc_test.toy": tests}
	type step struct {
		files map[string]string
		cov   string
		asked []string // sorted
		saved mapSave
	}
	// test_add and both data sets are affected. No map is kept yet, so the run
	// is of every test and names none.
	first := func(cov string, missing int) step {
		return step{calc, cov, nil, mapSave{Saved: true, Missing: missing}}
	}
	second := func(cov string, missing int) step {
		return step{zero, cov, []string{"test_tab", "test_zero"}, mapSave{Saved: true, Missing: missing}}
	}
	for _, c := range []struct {
		name  string
		steps []step
	}{
		{"none, then its table is not asked for", []step{
			first("pass test_add\npass test_tab/a\npass test_tab/b\n", 0),
			{zero, "pass test_zero\n", []string{"test_zero"}, mapSave{Saved: true}}}},
		{"one renamed", []step{
			first("pass test_add\npass test_tab/a\npass test_tab/renamed\n", 1),
			second("pass test_zero\npass test_tab/a\npass test_tab/renamed\n", 1)}},
		{"one dropped", []step{
			first("pass test_add\npass test_tab/a\n", 1),
			second("pass test_zero\npass test_tab/a\n", 1)}},
		{"one behind a panic", []step{
			first("pass test_add\npanic test_tab/a\n", 1),
			second("pass test_zero\npass test_tab/a\npass test_tab/b\n", 0)}},
		{"all behind a skip", []step{
			first("pass test_add\npass test_tab\n", 2),
			second("pass test_zero\npass test_tab/a\npass test_tab/b\n", 0)}},
		{"asked for by their own names, none reports", []step{
			first("pass test_add\n", 2),
			second("pass test_zero\npass test_tab/a\npass test_tab/b\n", 0)}},
		{"hidden over two checks, then back and broken", []step{
			first("pass test_add\npass test_tab/a\n", 1),
			second("pass test_zero\npass test_tab/a\n", 1),
			{zero, "pass test_tab/a\nfail test_tab/b\n", []string{"test_tab"}, mapSave{Saved: true}},
			{zero, "pass test_tab/a\npass test_tab/b\n", []string{"test_tab"}, mapSave{Saved: true}}}},
		{"its test is deleted", []step{
			first("pass test_add\npass test_tab/a\n", 1),
			{noTable, "pass test_zero\n", []string{"test_zero"}, mapSave{Saved: true}}}},
		{"a top-level test does not report", []step{
			{calc, "pass test_tab/a\npass test_tab/b\n", nil, mapSave{Why: "unrun"}}}},
		{"then the table asked for whole does not report", []step{
			first("pass test_add\npass test_tab/a\n", 1),
			{zero, "pass test_zero\n", []string{"test_tab", "test_zero"}, mapSave{Why: "unrun"}}}},
		{"then the table known by its notes alone does not report", []step{
			first("pass test_add\n", 2),
			{zero, "pass test_zero\n", []string{"test_tab", "test_zero"}, mapSave{Why: "unrun"}}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			root, log := toyProject(t)
			if err := os.WriteFile(filepath.Join(root, "calc_test.toy"), []byte(tests+table), 0o644); err != nil {
				t.Fatal(err)
			}
			green := built{name: "test_idle", calc: toyCalc, toolchain: "ours"}.in(t, root)
			for test, file := range map[string]string{"test_add": "calc.toy", "test_tab/a": "calc.toy", "test_tab/b": "calc.toy", "test_zero": "zero.toy"} {
				green.Map.Units = append(green.Map.Units, lang.Unit{Package: ".", Test: test, Ran: []lang.Block{{File: file, From: 1, To: 3}}})
			}
			if err := runwire.Kept.SaveHead(root, green); err != nil {
				t.Fatal(err)
			}
			conf := config()
			heard := hear(&conf)
			conf.Listings = &runner.Listings{}

			for i, s := range c.steps {
				var asked []string
				l := tableToy{pinned{toolchain: "ours", log: log}, s.cov, &asked}
				ch, problem := choose(runwire.Kept, git.Adapter{}, l, conf, root, s.files)
				if problem != "" {
					t.Fatal(problem)
				}
				defer func() { _ = os.RemoveAll(ch.dir) }()

				_, _, problem = chosenRun(runwire.Kept, git.Adapter{}, l, conf, root, s.files, ch)

				slices.Sort(asked)
				if problem != "" || !slices.Equal(asked, s.asked) {
					t.Errorf("check %d asked for %q (%q), want %q", i+1, asked, problem, s.asked)
				}
				if got := len(eventsOf[domainevent.ProvenMapDecided](heard)); got != i+1 {
					t.Errorf("check %d: heard of %d proven maps, want one of each check", i+1, got)
				}
				if got := lastSave(heard); got != s.saved {
					t.Errorf("check %d: heard %+v, want %+v", i+1, got, s.saved)
				}
			}
		})
	}
}

// A data set that the run of a table, a package or every test has no result
// for is noted, also if another package has one of its name (#2060); the
// data sets of a table asked for whole that reports nothing are not: no map
// is saved.
func TestProvenMapNotesTheMissingDataSets(t *testing.T) {
	units := []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}}
	tab, all := []lang.Unit{{Package: ".", Test: "test_tab"}}, []lang.Unit{{Package: "."}}
	b := []lang.UnitID{{".", "test_tab/b"}}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		cov   string
		want  []lang.UnitID // nil: no map saved
	}{
		{"of a table", tab, "fail test_tab/a\n", b},
		{"of a package", all, "pass test_add\nfail test_tab/a\n", b},
		{"of every test", nil, "pass test_add\nfail test_tab/a\n", b},
		{"one of its name in another package", all, "pass test_add\nfail test_tab/a\npackage other\npass test_tab/b\n", b},
		{"a package without the table's result", all, "pass test_add\n", nil},
		{"every test without the table's result", nil, "pass test_add\n", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			root, log := toyProject(t)
			l := wideRun{cov: c.cov, log: log}
			lastGreenOf(t, l, root, units)

			_, _, _ = coverageRun(git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap}, c.units)

			proven := runwire.Kept.Proven(root)
			if len(proven) != min(len(c.want), 1) {
				t.Fatalf("%d proven maps, want one: %v", len(proven), c.want != nil)
			}
			if c.want != nil && !slices.Equal(proven[0].Missing, c.want) {
				t.Errorf("missing %v, want %v", proven[0].Missing, c.want)
			}
		})
	}
}
