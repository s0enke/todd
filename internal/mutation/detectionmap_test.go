package mutation

import (
	"cmp"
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

// mapped is Go whose mutation run logs its functions to log and reports
// the canned mutants of those functions (all if none is named): killed and
// escaped by function, plus stray and strayKilled, escaped and killed in
// every report. With fails it fails.
type mapped struct {
	golang.Go
	killed, escaped map[string][]lang.Mutant
	stray           []lang.Mutant
	strayKilled     []lang.Mutant
	fails           bool
	log             string
}

func (mapped) Fingerprint() []string { return []string{"echo", "go1.26.6"} }

func (k mapped) Mutation(_ string, funcs []string) ([]string, string) {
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

// Pass one through the detection map (#657, Q94): a second run on the same
// production code, with the same tests in the mutated package, takes each
// function's answer from the first and runs only the functions it lacks.
// The edit of a test elsewhere (e2e) changes neither.
func TestPassOneMapped(t *testing.T) {
	add := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "add"}
	sub := lang.Mutant{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "sub"}
	two := lang.Mutant{File: "other.go", Line: 3, Mutator: "numbers/incrementer", Diff: "two"}
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	tests := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n\nfunc TestSub(t *testing.T) {}\n"
	e2e := func(word string) string {
		return "package e2e\n\nimport \"testing\"\n\nfunc TestE2E(t *testing.T) { t.Log(\"" + word + "\") }\n"
	}
	addSub := map[string]cycle.Target{".": {Funcs: []string{"Add", "Sub"}}}
	for _, c := range []struct {
		name     string
		first    map[string]cycle.Target // addSub if nil
		second   map[string]cycle.Target // first if nil
		files    map[string]string       // the project, besides go.mod, calc.go, its tests and e2e
		mutated  map[string]string       // the second run's, besides the e2e edit
		stray    []lang.Mutant
		killed   []lang.Mutant // strayKilled
		hidden   bool          // the adapter gives no test ids
		uncached bool          // no outcome store
		fails    bool
		keep     func(lang.Mutant) bool
		runs     []string // the second run's mutation runs
		left     []lang.Mutant
		problem  bool
	}{
		{name: "the same production code and tests", left: []lang.Mutant{add}},
		{name: "a function the first did not run", first: map[string]cycle.Target{".": {Funcs: []string{"Add"}}}, second: addSub,
			runs: []string{"mutation+Sub"}, left: []lang.Mutant{add}},
		{name: "a production edit", mutated: map[string]string{"calc.go": calc + "\n// soon\n"}, runs: []string{"mutation+Add+Sub"}, left: []lang.Mutant{add}},
		{name: "a changed helper in the package's tests", mutated: map[string]string{"calc_test.go": tests + "\nfunc helper() {}\n"},
			runs: []string{"mutation+Add+Sub"}, left: []lang.Mutant{add}},
		{name: "a test file of the package that does not parse", files: map[string]string{"bad_test.go": "package calc\n\nfunc ("},
			runs: []string{"mutation+Add+Sub"}, left: []lang.Mutant{add}},
		{name: "a mutant outside any function", files: map[string]string{"other.go": "package calc\n\nvar two = 2\n"}, stray: []lang.Mutant{two},
			runs: []string{"mutation+Add+Sub"}, left: []lang.Mutant{add, two}},
		{name: "a mutant in a function not asked for", first: map[string]cycle.Target{".": {Funcs: []string{"Add"}}}, stray: []lang.Mutant{sub},
			runs: []string{"mutation+Add"}, left: []lang.Mutant{add, sub}},
		{name: "a killed mutant in a function not asked for", first: map[string]cycle.Target{".": {Funcs: []string{"Add"}}}, killed: []lang.Mutant{sub},
			runs: []string{"mutation+Add"}, left: []lang.Mutant{add}},
		{name: "the whole package", first: map[string]cycle.Target{".": {Funcs: []string{"Add"}, Whole: true}}, runs: []string{"mutation+"}, left: []lang.Mutant{add}},
		{name: "an adapter without test ids", hidden: true, runs: []string{"mutation+Add+Sub"}, left: []lang.Mutant{add}},
		{name: "no outcome store", uncached: true, runs: []string{"mutation+Add+Sub"}, left: []lang.Mutant{add}},
		{name: "the run fails", fails: true, runs: []string{"mutation+Add+Sub"}, problem: true},
		{name: "kept lines only", keep: func(m lang.Mutant) bool { return m != add }},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": calc, "calc_test.go": tests, "README": "calc\n", "e2e/e2e_test.go": e2e("start")}
			maps.Copy(files, c.files)
			root := fixture.Committed(t, files)
			k := mapped{
				killed:  map[string][]lang.Mutant{"Add": nil, "Sub": {sub}},
				escaped: map[string][]lang.Mutant{"Add": {add}},
				stray:   c.stray, strayKilled: c.killed, fails: c.fails, log: filepath.Join(t.TempDir(), "runs"),
			}
			var l lang.Language = k
			if c.hidden {
				l = struct{ lang.Language }{k}
			}
			cfg := runner.LoadConfig()
			cfg.TestTimeout = 10 * time.Second
			cfg.Cache = t.TempDir()
			first, second, keep := c.first, c.second, c.keep
			if first == nil {
				first = addSub
			}
			if second == nil {
				second = first
			}
			if keep == nil {
				keep = func(lang.Mutant) bool { return true }
			}
			run := func(targets map[string]cycle.Target, mutated map[string]string) ([]lang.Mutant, string, []string) {
				cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
				if c.uncached {
					cfg.Outcomes = nil
				}
				left, problem := PassOneMapped(targets, l, l, cfg, root, mutated, keep)
				b, err := os.ReadFile(k.log)
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				return left, problem, strings.Fields(string(b))
			}
			_, problem, before := run(first, map[string]string{"e2e/e2e_test.go": e2e("first")})
			mutated := map[string]string{"e2e/e2e_test.go": e2e("second")}
			maps.Copy(mutated, c.mutated)

			left, again, runs := run(second, mutated)

			runs = runs[len(before):]
			byLine := func(a, b lang.Mutant) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line)) }
			slices.SortFunc(left, byLine)
			if (problem != "") != c.problem || (again != "") != c.problem || !slices.Equal(runs, c.runs) || !slices.Equal(left, c.left) {
				t.Errorf("got %v, runs %v, problems %q, %q; want %v, runs %v, a problem: %v", left, runs, problem, again, c.left, c.runs, c.problem)
			}
		})
	}
}
