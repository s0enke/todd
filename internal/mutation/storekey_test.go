package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The hit and miss lines of map pass one say which key the answer has
// (#1391): that of the package's reach, or that of the whole tree.
func TestPassOneMappedByLogsTheKeyOfAnAnswer(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reach map[string]map[string]bool
		want  []string
	}{
		{"a reach", map[string]map[string]bool{"calc": {"calc": true}}, []string{"store miss reach", "store hit reach"}},
		{"no reach known", nil, []string{"store miss tree", "store hit tree"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := keyLines(t, tc.reach); !slices.Equal(got, tc.want) {
				t.Errorf("lines %v, want %v", got, tc.want)
			}
		})
	}
}

// keyLines are the message and key of each store line of map pass one, in
// order, of two equal mapped pass ones of calc's add with reach.
func keyLines(t *testing.T, reach map[string]map[string]bool) []string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
	})
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	cov := lang.CoverageMap{Packages: map[string]string{"example/calc": "calc"}, Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}}}
	facts := SelectionFacts{
		Reach: reach,
		Built: map[string]bool{"calc/calc.toy": true},
	}
	for range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, k, BoundSelection(testruntest.MapOf(cov), k, c, root, nil, facts), c, root, map[string]string{}, func(lang.Mutant) bool {
			return true
		}); problem != "" {
			t.Fatal(problem)
		}
	}
	f, err := os.Open(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var lines []string
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store, Key string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Store == "map pass one" {
			lines = append(lines, rec.Msg+" "+rec.Key)
		}
	}
	return lines
}
