package result

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
)

// With a coverage map beside the record of the last green, that map, not
// HEAD's, says which tests an edit affects (#559).
func TestStateReadsTheRecordsMap(t *testing.T) {
	t.Run("affected tests", func(t *testing.T) {
		root, log := toyProject(t)
		l := toyCanned{dirty: toyGreen, all: toyGreen, units: toyRed, cov: toyCovMap, log: log}
		if s, problem := BeforeOf(git.Adapter{}, l, config(), root, nil); problem != "" || s.Result != lang.Green {
			t.Fatalf("before: %v %q", s.Result, problem)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		head, _ := runner.Kept().Head(root) // test_add ran calc.toy
		record := head
		record.Map.Units = []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "zero.toy", From: 1, To: 3}}}}
		if err := cachedir.Write(root, "last-green-map.json", record); err != nil {
			t.Fatal(err)
		}

		s, problem := State(git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap}, false)

		if got := runs(t, log); problem != "" || s.Result != lang.Green || !slices.Equal(got, []string{"dirty"}) {
			t.Errorf("got %v %q, runs %v; want green, runs [dirty]: no test of the record's map ran calc.toy", s.Result, problem, got)
		}
	})
	t.Run("a test edit's helpers", func(t *testing.T) {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		root := fixture.Committed(t, map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile})
		units := lang.CoverageMap{
			Units:    []lang.Unit{{Package: ".", Test: "test_two"}, {Package: ".", Test: "test_four"}},
			Packages: map[string]string{".": "."},
		}
		for _, m := range []struct {
			name, helpers string
			save          func(covermap.Cache) error
		}{
			{"HEAD's", helpersFile, func(c covermap.Cache) error { return runner.Kept().SaveHead(root, c) }},
			{"the record's", helpersThree, func(c covermap.Cache) error { return cachedir.Write(root, "last-green-map.json", c) }},
		} {
			tree := t.TempDir() // as a shadow copy has it: no .git
			fixture.WriteFile(t, filepath.Join(tree, "helpers_test.toy"), m.helpers)
			fixture.WriteFile(t, filepath.Join(tree, "other_test.toy"), otherFile)
			scanned, err := staleness.Scan(git.Adapter{}, tree, toy.Toy{})
			if err == nil {
				err = m.save(covermap.Cache{Tree: scanned, Map: units})
			}
			if err != nil {
				t.Fatalf("%s map: %v", m.name, err)
			}
		}

		s, problem := State(git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"helpers_test.toy": helpersThree}, false)

		want := map[lang.UnitID]bool{{".", "test_two"}: true}
		if problem != "" || s.Result != lang.Green || !maps.Equal(s.Units, want) {
			t.Errorf("got %v %v, %q; want green %v: the helper is as at the record's map", s.Result, s.Units, problem, want)
		}
	})
}
