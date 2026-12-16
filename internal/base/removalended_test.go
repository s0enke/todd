package base

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A removal of sub's body: its test test_sub deleted, and test_add trimmed
// of a line, at the removal's end.
const (
	removalCalc    = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	removalRemoved = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n}\n"
	removalTests   = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n\t[ \"$(add 1 1)\" = 2 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	removalEnd     = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
)

// removalStarted is a root at a last green of removalCalc and
// removalTests, with its map, after the removal's production step; and
// that map's units moved through the step's deletion.
func removalStarted(t *testing.T) (root string, last covcache.Cache, moved lang.CoverageMap) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, map[string]string{"calc.toy": removalCalc, "calc_test.toy": removalTests})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": removalCalc, "calc_test.toy": removalTests}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	tree, err := covcache.Scan(root, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	last = covcache.Cache{Tree: tree, Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
	}}}
	if err := covcache.Write(root, mapFile, last); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), removalRemoved)
	moved = lang.CoverageMap{Packages: last.Map.Packages, Units: []lang.Unit{last.Map.Units[0], {Package: ".", Test: "test_sub"}}}
	return root, last, moved
}

// An allowed green removal end is a judged step (#1384): the record moves
// to the tree as it is, and the map beside it is the last green's moved
// through the removal, of the new production files.
func TestRemovalEndedMovesTheRecordAndTheMap(t *testing.T) {
	root, _, moved := removalStarted(t)
	v := judge.Allowed("refactor", judge.State{Result: lang.Green})

	got := RemovalEnded(toy.Toy{}, root, "calc_test.toy", removalEnd, v, moved)

	r, _ := Load(root)
	saved, _ := covcache.Read[covcache.Cache](root, mapFile)
	sum := sha256.Sum256([]byte(removalRemoved))
	h := hex.EncodeToString(sum[:])
	if got != v || r.Files["calc.toy"] != h || saved.Tree.Files["calc.toy"] != h {
		t.Errorf("verdict %v, record's calc.toy %s, map's %s; want %v, both %s", got, r.Files["calc.toy"], saved.Tree.Files["calc.toy"], v, h)
	}
}

// A removal step that is red or denied is no end (#1384): the record and
// the map stay.
func TestRemovalEndedLeavesARedOrDeniedStep(t *testing.T) {
	for _, v := range []judge.Verdict{
		judge.Allowed("red", judge.State{Result: lang.Red}),
		judge.Denied("weakened", "a mutant survives"),
	} {
		root, last, moved := removalStarted(t)
		was, _ := Load(root)

		RemovalEnded(toy.Toy{}, root, "calc_test.toy", removalEnd, v, moved)

		r, _ := Load(root)
		saved, _ := covcache.Read[covcache.Cache](root, mapFile)
		if !reflect.DeepEqual(r, was) || !reflect.DeepEqual(saved, last) {
			t.Errorf("%v: record %v, map %v; want both kept", v, r, saved)
		}
	}
}

// A test the removal end trimmed stays in the map as after a green test
// edit (#1384): its last green's shape and its moved unit, so the map
// lists it stale against the tree as it is. A deleted test's unit leaves.
func TestRemovalEndedKeepsATrimmedTest(t *testing.T) {
	root, last, moved := removalStarted(t)

	RemovalEnded(toy.Toy{}, root, "calc_test.toy", removalEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved)

	saved, _ := covcache.Read[covcache.Cache](root, mapFile)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), removalEnd)
	now, err := covcache.Scan(root, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	stale, all := covcache.StaleThrough(saved, now, root, func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, nil })
	var tests []string
	for _, u := range saved.Map.Units {
		tests = append(tests, u.Test)
	}
	if !reflect.DeepEqual(saved.Tree.Tests["calc_test.toy"], last.Tree.Tests["calc_test.toy"]) || !slices.Equal(tests, []string{"test_add"}) {
		t.Errorf("map's tests %v, units %v; want the last green's, test_add's", saved.Tree.Tests["calc_test.toy"], tests)
	}
	if all || len(stale) != 1 || stale[0].Test != "test_add" {
		t.Errorf("stale %v (all %v), want test_add", stale, all)
	}
}
