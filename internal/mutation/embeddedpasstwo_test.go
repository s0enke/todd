package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// embeddedRuns is passTwoUnits whose run of all tests passes them and
// logs "all".
type embeddedRuns struct{ passTwoUnits }

func (k embeddedRuns) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `echo "pass test_add"; echo all >> "$1"`, "sh", k.log}
}

// A mutant in a file the tests embed runs all tests with the detection map
// too: a test may run the file as a copy coverage cannot see.
func TestPassTwoRunsUnitsOfEmbeddedFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": "test_add() {\n\tbash calc.toy\n}\n",
	})
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	k := embeddedRuns{passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")}}
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	cov := lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc_test.toy", From: 2, To: 2}}}},
		Packages: map[string]string{".": "."},
		Embedded: []string{"calc.toy"},
	}

	if _, _, problem := DetectedIn(k, c, root, map[string]string{}, []lang.Mutant{m}, cov); problem != "" {
		t.Fatal(problem)
	}

	if got := runLines(t, k.log); !slices.Equal(got, []string{"all"}) {
		t.Errorf("ran %v, want all tests", got)
	}
}
