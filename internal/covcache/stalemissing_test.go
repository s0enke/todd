package covcache

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// tableMissing is a map that knows the data set TestTab/a, which ran Sub,
// and notes TestTab/b as missing.
func tableMissing() covermap.Cache {
	c := cached()
	c.Tree.Tests["calc_test.go"].Tests["TestTab"] = "tt1"
	c.Map.Units = append(c.Map.Units, lang.Unit{Package: "calc", Test: "TestTab/a", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}})
	c.Missing = []lang.UnitID{{"calc", "TestTab/b"}}
	return c
}

// Whatever makes a data set of a noted table stale, only the table runs
// (#2060): here a changed unseen file whose line stands for one that
// TestTab/a ran.
func TestStaleMissingTableAloneForAnUnseenFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "README", Line: 1}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}, nil
	}
	was, now := tableMissing(), tableMissing().Tree
	was.Map.Unseen = []string{"README"}
	now.Files["README"] = "r2"

	stale, by, all := staleness.StaleWith(was, now, root, standing, nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Test)
	}
	if want := map[string]int{"by_unseen": 1, "by_missing": 1}; all || len(got) != 2 || !slices.Contains(got, "TestSub") || !slices.Contains(got, "TestTab") || !maps.Equal(by, want) {
		t.Errorf("stale %v by %v (all: %v), want TestSub and TestTab by %v", got, by, all, want)
	}
}

// A failed data set of a noted table is not affected beside the table
// (#2060), as a run of both would run it twice. One of a table that the
// tree no longer has is not affected at all.
func TestAffectedMissingTableAloneWhenADataSetFailed(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*covermap.Tree)
		want   []string
	}{
		{"nothing changed", func(*covermap.Tree) {}, []string{"TestTab"}},
		{"its test is gone", func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			delete(n.Tests["calc_test.go"].Tests, "TestTab")
		}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			was, now := tableMissing(), tableMissing().Tree
			was.Map.Units[len(was.Map.Units)-1].Failed = true
			c.change(&now)

			units := staleness.AffectedWith(was, now, "", nil, nil, nil)

			var got []string
			for _, u := range units {
				got = append(got, u.Test)
			}
			if units == nil || !slices.Equal(got, c.want) {
				t.Errorf("affected %q (all: %v), want %q", got, units == nil, c.want)
			}
		})
	}
}

// A data set the map notes as missing makes its whole top-level test stale
// (#2060), once and in place of its other data sets: a run of the table finds
// it again, if it is still there. Nothing asks for a test the tree no longer
// has, nor by name for one whose package runs whole.
func TestStaleRunsTheTableOfAMissingDataSet(t *testing.T) {
	for _, c := range []struct {
		name    string
		missing []lang.UnitID
		change  func(*covermap.Tree)
		stale   []string
		by      map[string]int
	}{
		{"none missing", nil, func(*covermap.Tree) {}, nil, map[string]int{}},
		{"one", []lang.UnitID{{"calc", "TestTab/b"}}, func(*covermap.Tree) {}, []string{"calc:TestTab"}, map[string]int{"by_missing": 1}},
		{"two of one table", []lang.UnitID{{"calc", "TestTab/b"}, {"calc", "TestTab/c/d"}}, func(*covermap.Tree) {}, []string{"calc:TestTab"}, map[string]int{"by_missing": 1}},
		{"another ran the changed code", []lang.UnitID{{"calc", "TestTab/b"}}, func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
		}, []string{"calc:TestSub", "calc:TestTab"}, map[string]int{"by_func": 1, "by_missing": 1}},
		{"its test is gone", []lang.UnitID{{"calc", "TestTab/b"}}, func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			delete(n.Tests["calc_test.go"].Tests, "TestTab")
		}, nil, map[string]int{}},
		{"its package runs whole", []lang.UnitID{{"calc", "TestTab/b"}}, func(n *covermap.Tree) {
			n.Files["README"] = "r2" // no test file: package calc runs whole
		}, []string{"calc:"}, map[string]int{"whole_pkgs": 1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was, now := tableMissing(), tableMissing().Tree
			was.Missing = c.missing
			c.change(&now)

			stale, by, all := staleness.StaleWith(was, now, "", nil, nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if all || !slices.Equal(got, c.stale) || !maps.Equal(by, c.by) {
				t.Errorf("stale %v by %v (all: %v), want %v by %v", got, by, all, c.stale, c.by)
			}
		})
	}
}
