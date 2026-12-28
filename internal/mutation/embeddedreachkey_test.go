package mutation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// An embedded file stays in a package's key when a unit of the package
// covers it (#1913, Q105), and leaves it when none does, built or not. A
// file in a linked dir or one a unit read stays, as does each embedded file
// if a unit can't tell what it read. An embedded file the map does not list
// is not built, and stays. The whole tree's key stays with no answer for an
// embedded file, and with a unit that failed while mapped: it covers all.
func TestPassOneMappedByKeysAnEmbeddedFileOnTheUnitsCoveringIt(t *testing.T) {
	const helper, page, util = "helper/main.toy", "helper/page.html", "util/util.toy"
	read := &lang.Reads{}
	calc := lang.Unit{Package: "example/calc", Test: "test_add", Read: read}
	shop := lang.Unit{Package: "example/shop", Test: "test_add", Read: read}
	reader, blind, failed := calc, calc, calc
	reader.Read, blind.Read, failed.Failed = &lang.Reads{Files: []string{helper}}, nil, true
	by := func(us ...lang.Unit) map[string][]lang.Unit { return map[string][]lang.Unit{helper: us, page: nil} }
	for _, tc := range []struct {
		name     string
		units    []lang.Unit
		embedded map[string][]lang.Unit
		linked   string // a dir calc's tests link beside their own
		change   string
		hits     int
	}{
		{"no unit covers it", []lang.Unit{calc, shop}, by(), "", helper, 1},
		{"no unit covers it, and no build compiles it", []lang.Unit{calc, shop}, by(), "", page, 1},
		{"a unit of the package covers it", []lang.Unit{calc, shop}, by(shop, calc), "", helper, 0},
		{"a unit of another package covers it", []lang.Unit{calc, shop}, by(shop), "", helper, 1},
		{"the package links its dir", []lang.Unit{calc, shop}, by(), "helper", helper, 0},
		{"a unit of the package read it", []lang.Unit{reader, shop}, by(), "", helper, 0},
		{"a unit of the package can't tell what it read", []lang.Unit{blind, shop}, by(), "", helper, 0},
		{"such a unit, and another file changes", []lang.Unit{blind, shop}, by(), "", util, 1},
		{"a unit of another package can't tell what it read", []lang.Unit{calc, {Package: "example/shop", Test: "test_add"}}, by(), "", helper, 1},
		{"no answer for another embedded file", []lang.Unit{calc, shop}, map[string][]lang.Unit{helper: nil}, "", util, 0},
		{"a unit of the package failed", []lang.Unit{failed, shop}, by(), "", util, 0},
		{"embedded now, and not in the map", []lang.Unit{calc, shop}, by(), "", "late/late.toy", 0},
	} {
		facts := SelectionFacts{
			Map:      lang.CoverageMap{Units: tc.units, Unseen: []string{helper, page}},
			Embedded: tc.embedded,
			Reach:    map[string]map[string]bool{"calc": {"calc": true, tc.linked: true}},
		}
		t.Run(tc.name, func(t *testing.T) {
			if hits := embeddedKeyHits(t, facts, tc.change, false); hits != tc.hits {
				t.Errorf("the tree's file changed: %d store hits, want %d", hits, tc.hits)
			}
			if hits := embeddedKeyHits(t, facts, tc.change, true); hits != tc.hits {
				t.Errorf("the edit changes the file: %d store hits, want %d", hits, tc.hits)
			}
		})
	}
}

// embeddedKeyHits is the number of store hits of two mapped pass ones of
// calc's add by facts, with file at another content in each: the tree's, or
// with edit the edit's. The built files are those no package embeds.
func embeddedKeyHits(t *testing.T, facts SelectionFacts, file string, edit bool) int {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": test,
		"helper/main.toy":    "one() {\n\techo 1\n}\n",
		"helper/page.html":   "one\n",
		"late/late.toy":      "one() {\n\techo 1\n}\n",
		"util/util.toy":      "one() {\n\techo 1\n}\n",
	})
	facts.Map.Packages = map[string]string{"example/calc": "calc", "example/shop": "shop"}
	facts.Built = map[string]bool{"calc/calc.toy": true, "util/util.toy": true}
	facts.MapTree = map[string]string{"calc/calc_test.toy": covcache.FileHash([]byte(test))}
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	for _, content := range []string{"two() {\n\techo 2\n}\n", "two() {\n\techo 3\n}\n"} {
		mutated := map[string]string{}
		if edit {
			mutated[file] = content
		} else if err := os.WriteFile(filepath.Join(root, file), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(git.Adapter{}, targets, k, NewSelection(k, c, root, facts), c, root, mutated, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	return len(storeHits(t, c.Metrics))
}
