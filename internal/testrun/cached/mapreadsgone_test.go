package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A deleted test that read a changed data file does not stand for its
// package: no test there is known to read the file, so the package runs
// whole (#1528), and no run asks for the deleted name.
func TestMapRunsThePackageOfAGoneReaderWhole(t *testing.T) {
	tree := func(data string, tests map[string]string) covermap.Tree {
		c := calc(1, "sub", "add", "old")
		c.Files["p/testdata/in.txt"] = data
		c.Files["p/calc_test.go"] = data + " tests"
		c.Tests["p/calc_test.go"] = covermap.TestFile{Tests: tests}
		return c
	}
	reader, other := ran("TestReads", 1), ran("TestAdd", 1)
	reader.Read, other.Read = &lang.Reads{Files: []string{"p/testdata/in.txt"}}, &lang.Reads{}
	before := covermap.Cache{
		Tree: tree("old", map[string]string{"TestAdd": "add", "TestReads": "reads"}),
		Map:  lang.CoverageMap{Units: []lang.Unit{reader, other}, Packages: packages},
	}
	run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{other}, Packages: packages}}}
	m, _ := asking(tree("new", map[string]string{"TestAdd": "add"}), run, &mapList{kept: []covermap.Cache{before}})

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

	if want := []string{"/root map[f:set] [p.]"}; !slices.Equal(run.asked, want) {
		t.Errorf("ran %q, want %q: the package whole", run.asked, want)
	}
}
