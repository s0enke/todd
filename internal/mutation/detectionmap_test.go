package mutation

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// ided is toy with a fingerprint and test ids for the detection map
// (testIDer), as Go has: a test's id is its body and the bodies of the
// package's test helpers, so a changed helper changes every id and a
// comment none.
type ided struct{ fingerprinted }

func (ided) TestIDs(pkg, _ []lang.Shape) map[string]string {
	helpers := ""
	for _, s := range pkg {
		for _, name := range slices.Sorted(maps.Keys(s.Funcs)) {
			if !strings.HasPrefix(name, "test_") {
				helpers += s.Funcs[name].Body
			}
		}
	}
	ids := map[string]string{}
	for _, s := range pkg {
		for name, f := range s.Funcs {
			if strings.HasPrefix(name, "test_") {
				ids[name] = f.Body + helpers
			}
		}
	}
	return ids
}

// removed is the mutant toy's mutator reports for removing line of file,
// text.
func removed(file string, line int, text string) lang.Mutant {
	n := strconv.Itoa(line)
	return lang.Mutant{File: file, Line: line, Mutator: "statement/remove", ID: file + ":" + n, Diff: "@@ -" + n + " +" + n + " @@\n-" + text + "\n+:\n"}
}

// mapped is toy with test ids whose mutation run logs its functions to log
// and reports the canned mutants of those functions (all if none is
// named): killed and survived by function, plus stray and strayKilled,
// survived and killed in every report. With fails it fails.
type mapped struct {
	ided
	killed, escaped map[string][]lang.Mutant
	stray           []lang.Mutant
	strayKilled     []lang.Mutant
	fails           bool
	log             string
}

func (k mapped) Mutation(_ string, funcs []string) ([]string, string) {
	report := ""
	add := func(kind string, ms ...lang.Mutant) {
		for _, m := range ms {
			text := strings.TrimPrefix(strings.Split(m.Diff, "\n")[1], "-")
			report += kind + " " + m.File + " " + strconv.Itoa(m.Line) + " " + text + "\n"
		}
	}
	named := funcs
	if named == nil {
		named = slices.Sorted(maps.Keys(k.killed))
	}
	for _, f := range named {
		add("killed", k.killed[f]...)
		add("survived", k.escaped[f]...)
	}
	add("survived", k.stray...)
	add("killed", k.strayKilled...)
	exit := "0"
	if k.fails {
		exit = "1"
	}
	return []string{"sh", "-c", `echo "mutation+$2" >> "$1"; printf %s "$3" > report; exit $4`, "sh", k.log, strings.Join(funcs, "+"), report, exit}, "report"
}

// Pass one through the detection map (#657, Q94): a second run on the same
// production code, with the same tests in the mutated package, takes each
// function's answer from the first and runs only the functions it lacks.
// The edit of a test elsewhere (e2e) changes neither.
func TestPassOneMapped(t *testing.T) {
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	two := removed("other.toy", 1, "two=2")
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\n"
	e2e := func(word string) string {
		return "test_e2e() {\n\techo " + word + "\n}\n"
	}
	addSub := map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}
	for _, c := range []struct {
		name     string
		first    map[string]cycle.Target // addSub if nil
		second   map[string]cycle.Target // first if nil
		files    map[string]string       // the project, besides calc.toy, its tests and e2e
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
		{name: "a function the first did not run", first: map[string]cycle.Target{".": {Funcs: []string{"add"}}}, second: addSub,
			runs: []string{"mutation+sub"}, left: []lang.Mutant{add}},
		{name: "a production edit", mutated: map[string]string{"calc.toy": calc + "# soon\n"}, runs: []string{"mutation+add+sub"}, left: []lang.Mutant{add}},
		{name: "a changed helper in the package's tests", mutated: map[string]string{"calc_test.toy": tests + "helper() {\n\t:\n}\n"},
			runs: []string{"mutation+add+sub"}, left: []lang.Mutant{add}},
		{name: "a test file of the package that does not parse", files: map[string]string{"bad_test.toy": "test_bad() {\n"},
			runs: []string{"mutation+add+sub"}, left: []lang.Mutant{add}},
		{name: "a production file that does not parse", files: map[string]string{"broken.toy": "two() {\n"}, left: []lang.Mutant{add}},
		{name: "a mutant outside any function", files: map[string]string{"other.toy": "two=2\n"}, stray: []lang.Mutant{two},
			runs: []string{"mutation+add+sub"}, left: []lang.Mutant{add, two}},
		{name: "a mutant in a function not asked for", first: map[string]cycle.Target{".": {Funcs: []string{"add"}}}, stray: []lang.Mutant{sub},
			runs: []string{"mutation+add"}, left: []lang.Mutant{add, sub}},
		{name: "a killed mutant in a function not asked for", first: map[string]cycle.Target{".": {Funcs: []string{"add"}}}, killed: []lang.Mutant{sub},
			runs: []string{"mutation+add"}, left: []lang.Mutant{add}},
		{name: "the whole package", first: map[string]cycle.Target{".": {Funcs: []string{"add"}, Whole: true}}, runs: []string{"mutation+"}, left: []lang.Mutant{add}},
		{name: "an adapter without test ids", hidden: true, runs: []string{"mutation+add+sub"}, left: []lang.Mutant{add}},
		{name: "no outcome store", uncached: true, runs: []string{"mutation+add+sub"}, left: []lang.Mutant{add}},
		{name: "the run fails", fails: true, runs: []string{"mutation+add+sub"}, problem: true},
		{name: "kept lines only", keep: func(m lang.Mutant) bool { return m != add }},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"calc.toy": calc, "calc_test.toy": tests, "README": "calc\n", "e2e/e2e_test.toy": e2e("start")}
			maps.Copy(files, c.files)
			root := fixture.Committed(t, files)
			k := mapped{
				killed:  map[string][]lang.Mutant{"add": nil, "sub": {sub}},
				escaped: map[string][]lang.Mutant{"add": {add}},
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
			_, problem, before := run(first, map[string]string{"e2e/e2e_test.toy": e2e("first")})
			mutated := map[string]string{"e2e/e2e_test.toy": e2e("second")}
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
