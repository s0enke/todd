package covermap

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// calcMap is the map that the merge tests start from: TestAdd ran a line of
// Add and TestSub one of Sub, both in calc.go. Package calc/sub lives in sub.
func calcMap() lang.CoverageMap {
	return lang.CoverageMap{Units: []lang.Unit{
		{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
		{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
	}, Packages: map[string]string{"calc": ".", "calc/sub": "sub"}}
}

// Merge replaces the re-run units and keeps the others.
func TestMerge(t *testing.T) {
	old := calcMap()
	rerun := lang.CoverageMap{Units: []lang.Unit{{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 9, To: 9}}}}}

	got := Merge(old, rerun)

	ran := map[string][]lang.Block{}
	for _, u := range got.Units {
		ran[u.Test] = u.Ran
	}
	want := map[string][]lang.Block{"TestAdd": {{File: "calc.go", From: 4, To: 4}}, "TestSub": {{File: "calc.go", From: 9, To: 9}}}
	if !maps.EqualFunc(ran, want, slices.Equal) || len(got.Units) != 2 {
		t.Errorf("got %v, want %v", got.Units, want)
	}
}

// Merge keeps the packages, and adds the ones the re-run found (#211):
// without them a changed test file rebuilds the whole map. A Go re-run
// lists every package via go list (#821).
func TestMergeKeepsPackages(t *testing.T) {
	old := calcMap()
	rerun := lang.CoverageMap{Packages: map[string]string{"calc/sub": "sub", "calc/two": "two"}}

	got := Merge(old, rerun)

	want := map[string]string{"calc": ".", "calc/sub": "sub", "calc/two": "two"}
	if !maps.Equal(got.Packages, want) {
		t.Errorf("got %v, want %v", got.Packages, want)
	}
}

// A package re-run whole drops its old units: a test gone from it is gone
// from the map.
func TestMergeWholePackage(t *testing.T) {
	old := calcMap()
	rerun := lang.CoverageMap{Units: []lang.Unit{{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}}}}

	got := Merge(old, rerun, "calc")

	var tests []string
	for _, u := range got.Units {
		tests = append(tests, u.Test)
	}
	if !slices.Equal(tests, []string{"TestAdd"}) {
		t.Errorf("got %v, want [TestAdd]", tests)
	}
}

// Forget drops the units asked to re-run, each test's data sets with it
// (#156): the re-run returns those of now, so a data set renamed or a test
// turned into a table leaves no old unit behind (#227).
func TestForget(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{
		{Package: "calc", Test: "TestAdd/neg"}, {Package: "calc", Test: "TestAdd/pos"}, {Package: "calc", Test: "TestAddX"},
		{Package: "calc", Test: "TestSub"}, {Package: "calc", Test: "TestMul"}, {Package: "calc/two", Test: "TestAdd/neg"},
	}}

	got := Forget(m, []lang.Unit{{Package: "calc", Test: "TestAdd"}, {Package: "calc", Test: "TestSub"}})

	var names []string
	for _, u := range got.Units {
		names = append(names, u.Package+":"+u.Test)
	}
	if want := []string{"calc:TestAddX", "calc:TestMul", "calc/two:TestAdd/neg"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
}
