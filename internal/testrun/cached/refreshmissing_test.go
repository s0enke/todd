package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A map refresh that starts from a proven map that notes a data set as
// missing asks for the data set's whole table (#2060), and its line names
// the cause.
func TestRefreshRunsTheTableOfAMissingDataSet(t *testing.T) {
	now := calc(1, "sub2", "add", "new")
	row := func(name string) lang.Unit { return ran("TestTab/"+name, 9) }
	units := []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5), row("a"), oldQ}
	proven := covcache.Cache{Tree: now, Map: lang.CoverageMap{Units: units, Packages: packages}, Missing: []lang.UnitID{{"p", "TestTab/b"}}}
	store := &mapList{kept: []covcache.Cache{{Tree: was, Map: wasMap}}, proven: []covcache.Cache{proven}}
	rows := []lang.Unit{row("a"), row("b")}
	run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: rows, Packages: packages}, Ran: rows}}
	m, lines := asking(now, run, store)

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

	if len(run.asked) != 1 || run.asked[0] != "/root map[f:set] [p.TestTab]" {
		t.Errorf("ran %q, want the whole table, once", run.asked)
	}
	if want := "coverage map [cached stale units 2 total 5 timed_out false by_missing 1]"; len(*lines) != 2 || (*lines)[1] != want {
		t.Errorf("logged %q, want %q second", *lines, want)
	}
}
