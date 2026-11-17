package mutation

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Each outcome-store hit writes one "store hit" metrics line naming its
// store (#698), so the hit rate can be counted; a miss writes none. Each
// case runs twice on one store, the second time as a new check: the first
// run misses and stores, the second hits, unless it is a confirmation run
// (Q89), which takes nothing from the store.
func TestStoreHitsAreLogged(t *testing.T) {
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	calcTest := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	add := lang.Mutant{ID: "m1", File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	sub := lang.Mutant{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "sub"}
	unit := lang.Unit{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}
	// run is one check of a store path: files are its tree's edits.
	type run func(t *testing.T, c runner.Config, root, log string, files map[string]string)
	report := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := goMapped{killed: map[string][]lang.Mutant{"Add": nil}, escaped: map[string][]lang.Mutant{"Add": {add}}, log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, problem := Set(k, k, c, k.ParseSurvivors, root, ".", files, []string{"Add"}); problem != "" {
			t.Fatal(problem)
		}
	}
	passOne := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := goMapped{killed: map[string][]lang.Mutant{"Add": nil, "Sub": {sub}}, escaped: map[string][]lang.Mutant{"Add": {add}}, log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, problem := PassOneMapped(map[string]cycle.Target{".": {Funcs: []string{"Add", "Sub"}}}, k, k, c, root, files, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	mutant := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := goPassTwoUnits{log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		problems := make([]string, 1)
		MutantResult(problems, 0, k, c, root, files, func(lang.Mutant) []lang.Unit { return []lang.Unit{unit} }, add)
		if problems[0] != "" {
			t.Fatal(problems[0])
		}
	}
	passTwo := func(t *testing.T, c runner.Config, root, log string, files map[string]string) {
		k := goPassTwoUnits{log: log}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		cov := lang.CoverageMap{Units: []lang.Unit{unit}, Packages: map[string]string{"example.com/calc": "."}}
		if _, _, problem := DetectedIn(k, c, root, files, []lang.Mutant{add}, cov); problem != "" {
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
		{"detection map, pass two", passTwo, map[string]string{"calc_test.go": calcTest + "// again\n"}, false, []string{"map pass two"}},
		{"detection map, pass two, confirmed", passTwo, map[string]string{"calc_test.go": calcTest + "// again\n"}, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": calc, "calc_test.go": calcTest})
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

// goMapped is Go whose mutation run logs its functions to log and reports
// the canned mutants of those functions (all if none is named): killed and
// escaped by function, plus stray and strayKilled, escaped and killed in
// every report. With fails it fails.
type goMapped struct {
	golang.Go
	killed, escaped map[string][]lang.Mutant
	stray           []lang.Mutant
	strayKilled     []lang.Mutant
	fails           bool
	log             string
}

func (goMapped) Fingerprint() []string { return []string{"echo", "go1.26.6"} }

func (k goMapped) Mutation(_ string, funcs []string) ([]string, string) {
	type mutator struct {
		MutatorName, OriginalFilePath string
		OriginalStartLine             int
	}
	type entry struct {
		Mutator mutator
		Diff    string
	}
	report := map[string][]entry{"killed": {}, "escaped": {}}
	add := func(key string, ms ...lang.Mutant) {
		for _, m := range ms {
			report[key] = append(report[key], entry{mutator{m.Mutator, m.File, m.Line}, m.Diff})
		}
	}
	named := funcs
	if named == nil {
		named = slices.Sorted(maps.Keys(k.killed))
	}
	for _, f := range named {
		add("killed", k.killed[f]...)
		add("escaped", k.escaped[f]...)
	}
	add("escaped", k.stray...)
	add("killed", k.strayKilled...)
	b, _ := json.Marshal(report)
	exit := "0"
	if k.fails {
		exit = "1"
	}
	return []string{"sh", "-c", `echo "mutation+$2" >> "$1"; printf %s "$3" > report.json; exit $4`, "sh", k.log, strings.Join(funcs, "+"), string(b), exit}, "report.json"
}

// goPassTwoUnits is Go whose units runs pass every unit they run, or time
// out (go test's own panic) if timesOut, instead of running a toolchain.
// Each run logs the units it ran.
type goPassTwoUnits struct {
	golang.Go
	log      string
	timesOut bool
}

func (goPassTwoUnits) Fingerprint() []string { return []string{"echo", "go1.26.6"} }

func (k goPassTwoUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.passTwoRuns(units)
}

func (k goPassTwoUnits) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.passTwoRuns(units)
}

func (k goPassTwoUnits) passTwoRuns(units []lang.Unit) []string {
	script := `log=$1; out=$2; shift 2; names=
for t in "$@"; do
  names=$names+$t
  printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n' "$t"
  if [ -n "$out" ]; then printf '{"Action":"output","Package":"example.com/calc","Test":"%s","Output":"panic: test timed out after 1s\\n"}\n' "$t"; fi
  printf '{"Action":"pass","Package":"example.com/calc","Test":"%s"}\n' "$t"
done
echo "units$names" >> "$log"`
	out := ""
	if k.timesOut {
		out = "timeout"
	}
	argv := []string{"sh", "-c", script, "sh", k.log, out}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}
