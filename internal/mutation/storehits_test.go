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
)

// Each outcome-store hit writes one "store hit" metrics line naming its
// store (#698), so the hit rate can be counted; a miss writes none. Each
// case runs twice on one store, the second time as a new check: the first
// run misses and stores, the second hits, unless it is a confirmation run
// (Q89), which takes nothing from the store.
func TestStoreHitsAreLogged(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	calcTest := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	unit := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}
	// run is one check of a store path: files are its tree's edits.
	type run func(t *testing.T, c runner.Config, root, log string, files map[string]string)
	report := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, problem := SetBy(runwire.Broker, git.Adapter{}, k, plainSelection(k, c, root), c, k.ParseSurvivors, root, ".", files, []string{"add"}); problem != "" {
			t.Fatal(problem)
		}
	}
	passOne := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := mapped{killed: map[string][]lang.Mutant{"add": nil, "sub": {sub}}, escaped: map[string][]lang.Mutant{"add": {add}}, log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}, k, plainSelection(k, c, root), c, root, files, func(lang.Mutant) bool {
			return true
		}); problem != "" {
			t.Fatal(problem)
		}
	}
	mutant := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := passTwoUnits{log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		problems := make([]string, 1)
		MutantResult(git.Adapter{}, problems, 0, k, c, root, files, func(lang.Mutant) []lang.Unit { return []lang.Unit{unit} }, add)
		if problems[0] != "" {
			t.Fatal(problems[0])
		}
	}
	passTwo := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := passTwoUnits{log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		cov := lang.CoverageMap{Units: []lang.Unit{unit}, Packages: map[string]string{".": "."}}
		if _, _, problem := DetectedIn(git.Adapter{}, k, c, root, files, []lang.Mutant{add}, cov); problem != "" {
			t.Fatal(problem)
		}
	}
	for _, tc := range []struct {
		name    string
		run     run
		second  map[string]string // the second check's edits
		confirm bool              // the second check is a confirmation run
		want    []string          // the second check's stores hit
	}{
		{"mutation report", report, nil, false, []string{"report"}},
		{"detection map, pass one", passOne, nil, false, []string{"map pass one", "map pass one"}},
		{"Q71 mutant run", mutant, nil, false, []string{"mutant"}},
		{"Q71 mutant run, confirmed", mutant, nil, true, nil},
		{"detection map, pass two", passTwo, map[string]string{"calc_test.toy": calcTest + "# again\n"}, false, []string{"map pass two"}},
		{"detection map, pass two, confirmed", passTwo, map[string]string{"calc_test.toy": calcTest + "# again\n"}, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": calcTest})
			log := filepath.Join(t.TempDir(), "runs.log")
			c := runner.LoadConfig()
			c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
			tc.run(t, c, root, log, map[string]string{})
			first := storeHits(t, c.Metrics)
			c.Confirm = tc.confirm
			second := tc.second
			if second == nil {
				second = map[string]string{}
			}

			tc.run(t, c, root, log, second)

			if got := storeHits(t, c.Metrics)[len(first):]; len(first) != 0 || !slices.Equal(got, tc.want) {
				t.Errorf("first check hit %v, second %v; want none, then %v", first, got, tc.want)
			}
		})
	}
}

// storeHits are the store of each "store hit" line in the metrics file at
// path, in order; none if it is missing.
func storeHits(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var stores []string
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "store hit" {
			stores = append(stores, rec.Store)
		}
	}
	return stores
}
