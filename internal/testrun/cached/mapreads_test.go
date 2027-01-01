package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// The coverage map line counts the units that a changed data file made
// stale, because they read it (#1528).
func TestCoverageMapLineCountsReaders(t *testing.T) {
	tree := func(data string) covermap.Tree {
		c := calc(1, "sub", "add", "old")
		c.Files["p/testdata/in.txt"] = data
		return c
	}
	reader := ran("TestAdd", 1)
	reader.Read = &lang.Reads{Files: []string{"p/testdata/in.txt"}}
	quiet := lang.Unit{Package: "q", Test: "TestOld", Read: &lang.Reads{}}
	before := covermap.Taken{Tree: tree("old"), Map: lang.CoverageMap{Units: []lang.Unit{reader, quiet}, Packages: packages}}
	run := &cannedRun{a: testrun.MapA{Map: before.Map}}
	m, _ := asking(tree("new"), run, &mapList{kept: []covermap.Taken{before}})
	var line []any
	m.Log = func(msg string, args ...any) {
		if msg == "coverage map" {
			line = args
		}
	}
	m.Events = lined(m.Log)

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

	if i := slices.Index(line, any("by_read")); i < 0 || line[i+1] != 1 {
		t.Errorf("coverage map line %v; want by_read 1", line)
	}
	if want := []string{"/root map[f:set] [p.TestAdd:1]"}; !slices.Equal(run.asked, want) {
		t.Errorf("ran %q, want %q: the reader alone", run.asked, want)
	}
}
