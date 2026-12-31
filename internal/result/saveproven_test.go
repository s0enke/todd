package result

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// saveProven takes no result of the chosen map for a unit the run was asked
// for (Q140): a data set of a table and a test of a package run whole have
// the run's result or none.
func TestSaveProvenCarriesNoUnitTheRunWasAskedFor(t *testing.T) {
	root, _ := toyProject(t)
	from := covermap.Taken{Map: lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_keep"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}, {Package: "other", Test: "test_old"}},
		Packages: map[string]string{".": ".", "other": "other"},
	}}
	ran := []lang.Unit{{Package: ".", Test: "test_tab/b", Failed: true}, {Package: "other", Test: "test_new"}}
	ch := choice{units: []lang.Unit{{Package: ".", Test: "test_tab"}, {Package: "other"}}, from: from}
	list := func() ([]byte, int, bool, error) { return nil, 0, false, nil }

	why := saveProven(runwire.Kept, toy.Toy{}, list, root, covermap.Tree{}, ch, ran, lang.CoverageMap{Units: ran, Packages: from.Map.Packages})

	proven := runwire.Kept.Proven(root)
	if why != "" || len(proven) != 1 {
		t.Fatalf("%d proven maps (%q), want 1", len(proven), why)
	}
	got := map[lang.UnitID]bool{}
	for _, u := range proven[0].Map.Units {
		got[lang.UnitID{u.Package, u.Test}] = u.Failed
	}
	if want := map[lang.UnitID]bool{{".", "test_keep"}: false, {".", "test_tab/b"}: true, {"other", "test_new"}: false}; !maps.Equal(got, want) {
		t.Errorf("units (failed) %v, want %v", got, want)
	}
}
