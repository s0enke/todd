package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// offRootMutantUnits is passTwoUnits for the off-root store test: its own
// type, so the shared fake stays as it is.
type offRootMutantUnits struct{ passTwoUnits }

// The store keys a mutant run by the check's root (#1295): a mutant run in
// another root, as lost since held runs the last green's mutants in a copy
// of it, neither stores its outcome for the check's tree nor takes the
// check's.
func TestMutantResultOffRootSkipsStore(t *testing.T) {
	files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"}
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	unit := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}
	for _, tc := range []struct {
		name          string
		first, second bool // the run is in the other root
	}{
		{"stored off root", true, false},
		{"taken off root", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, files)
			other := fixture.Committed(t, files)
			k := offRootMutantUnits{passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")}}
			c := runner.LoadConfig()
			c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
			for _, off := range []bool{tc.first, tc.second} {
				in := root
				if off {
					in = other
				}
				c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root} // a check of root
				problems := make([]string, 1)
				MutantResult(toddignore.VCS, problems, 0, k, c, in, map[string]string{}, func(lang.Mutant) []lang.Unit { return []lang.Unit{unit} }, add)
				if problems[0] != "" {
					t.Fatal(problems[0])
				}
			}

			if hits := storeHits(t, c.Metrics); len(hits) > 0 {
				t.Errorf("store hits %v, want none", hits)
			}
		})
	}
}
