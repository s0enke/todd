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

// An embedded file stays in the key of a package whose tests link a dir
// above it, though no unit covers it (#1913): the embedder is in one of
// those dirs, and a mutant can take the branch that uses the file, which no
// unmutated run took. With no such dir linked the units decide, for a file a
// build compiles as for any other.
func TestPassOneMappedByKeysAnEmbeddedFileBelowALinkedDir(t *testing.T) {
	calc := lang.Unit{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}
	blind := calc
	blind.Read = nil
	for _, tc := range []struct {
		name     string
		unit     lang.Unit
		linked   string // a dir calc's tests link beside their own
		covering []lang.Unit
		built    bool
		hits     int
	}{
		{"the dir above is linked", calc, "web/pages", nil, false, 0},
		{"a dir further up is linked", calc, "web", nil, false, 0},
		{"the root is linked", calc, ".", nil, false, 0},
		{"a dir beside it is linked", calc, "web/other", nil, false, 1},
		{"a dir with the start of its name is linked", calc, "we", nil, false, 1},
		{"a build compiles it, and the dir above is linked", calc, "web/pages", nil, true, 0},
		{"a build compiles it", calc, "util", nil, true, 1},
		{"a build compiles it, and a unit covers it", calc, "util", []lang.Unit{calc}, true, 0},
		{"a build compiles it, and a unit can't tell what it read", blind, "util", nil, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const page = "web/pages/en/page.toy"
			facts := SelectionFacts{
				Map:      lang.CoverageMap{Units: []lang.Unit{tc.unit}, Unseen: []string{page}, Packages: map[string]string{"example/calc": "calc"}},
				Embedded: map[string][]lang.Unit{page: tc.covering},
				Reach:    map[string]map[string]bool{"calc": {"calc": true, tc.linked: true}},
				Built:    map[string]bool{"calc/calc.toy": true, page: tc.built},
			}
			if hits := embedderKeyHits(t, facts, page); hits != tc.hits {
				t.Errorf("%d store hits, want %d", hits, tc.hits)
			}
		})
	}
}

// embedderKeyHits is the number of store hits of two mapped pass ones of
// calc's add by facts, with file at another content in each.
func embedderKeyHits(t *testing.T, facts SelectionFacts, file string) int {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": test,
		file:                 "one() {\n\techo 1\n}\n",
	})
	facts.MapTree = map[string]string{"calc/calc_test.toy": covcache.FileHash([]byte(test))}
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	for _, content := range []string{"two() {\n\techo 2\n}\n", "two() {\n\techo 3\n}\n"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(git.Adapter{}, targets, k, NewSelection(k, c, root, facts), c, root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	return len(storeHits(t, c.Metrics))
}
