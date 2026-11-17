package refactor

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

const (
	module = "module example.com/calc\n\ngo 1.24\n"
	calc   = "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	tests  = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	// mark is in every edit: by it the canned runs see the tree after it.
	mark  = "should be"
	green = `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}` + "\n" + `{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}` + "\n"
	red   = `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}` + "\n" + `{"Action":"fail","Package":"example.com/calc","Test":"TestAdd"}` + "\n"
	built = `{"Action":"fail","Package":"example.com/calc","FailedBuild":"example.com/calc"}` + "\n"
	// TestAdd ran Add, TestSub ran Sub.
	covMap = `{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000},` +
		`{"Package":"example.com/calc","Test":"TestSub","Ran":[{"File":"calc.go","From":7,"To":9}],"Elapsed":1000000}],"Packages":{"example.com/calc":"."}}`
	// covE2E is covMap with TestE2E of package e2e, which ran Add.
	covE2E = `{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000},` +
		`{"Package":"example.com/calc/e2e","Test":"TestE2E","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000}],"Packages":{"example.com/calc":".","example.com/calc/e2e":"e2e"}}`
	e2e = "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	// addRan: the changed TestAdd ran Add.
	addRan = "mode: set\nexample.com/calc/calc.go:3.24,5.2 1 1\n"
)

// The edits of tests.
var (
	reworded  = strings.Replace(tests, `"want 5"`, `"Add(2, 3) should be 5"`, 1)
	more      = tests + "\n// should be\nfunc TestMore(t *testing.T) {}\n"
	seeded    = reworded + "\nvar seed = 1\n"
	e2eWorded = strings.Replace(e2e, `"want 5"`, `"Add(2, 3) should be 5"`, 1)
)

// Mutants of calc.go: add in Add, sub in Sub, outside in no function; two
// in other.go, outside any function; gone's file is not there, torn's does
// not parse, astray's diff does not apply.
var (
	add     = lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	sub     = lang.Mutant{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "@@ -8 +8 @@\n-\treturn a - b\n+\treturn a + b\n"}
	outside = lang.Mutant{File: "calc.go", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\n+\n"}
	two     = lang.Mutant{File: "other.go", Line: 3, Mutator: "numbers/incrementer", Diff: "@@ -3 +3 @@\n-var two = 2\n+var two = 3\n"}
	gone    = lang.Mutant{File: "gone.go", Line: 3, Mutator: "numbers/incrementer", Diff: "@@ -3 +3 @@\n-var two = 2\n+var two = 3\n"}
	torn    = lang.Mutant{File: "torn.go", Line: 3, Mutator: "numbers/incrementer", Diff: "@@ -3 +3 @@\n-var two = 2\n+var two = 3\n"}
	astray  = lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -9 +9 @@\n-\tnot in calc.go\n+\tnor this\n"}
)

// report is mutago's report with mutants under key (killed, escaped).
func report(t *testing.T, key string, ms ...lang.Mutant) string {
	t.Helper()
	type mutator struct {
		MutatorName, OriginalFilePath string
		OriginalStartLine             int
	}
	type entry struct {
		Mutator mutator
		Diff    string
	}
	es := []entry{}
	for _, m := range ms {
		es = append(es, entry{mutator{m.Mutator, m.File, m.Line}, m.Diff})
	}
	b, err := json.Marshal(map[string][]entry{key: es})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// scripted is Go whose runs print canned output instead of running a
// toolchain: named (or fails, or hangs) for the named tests before the edit,
// all for every test, cov (covMap if empty) for the coverage map, profile for
// the changed tests' coverage run, mutago's reports before and after the
// edit; the ...Fails runs fail. A unit fails before the edit if calc.go has
// catch, never after it. Each run appends to log: named+ its tests, all, map,
// coverage+ its tests, mutation-before or -after + its functions
// (tests-mutation- for a run of only some tests), units+ its tests.
type scripted struct {
	golang.Go
	named, all, profile, before, after, cov string
	catch                                   string
	namedFails, namedHangs                  bool
	coverageFails, beforeFails              bool
	afterFails, mapFails                    bool
	log                                     string
}

func (k scripted) NamedTestsCommand(_ time.Duration, tests []string) []string {
	run := "named+" + strings.Join(slices.Sorted(slices.Values(tests)), "+")
	switch {
	case k.namedFails:
		return []string{"sh", "-c", `echo "$2" >> "$1"; exit 3`, "sh", k.log, run}
	case k.namedHangs:
		return []string{"sh", "-c", `echo "$2" >> "$1"; sleep 5`, "sh", k.log, run}
	}
	return []string{"sh", "-c", `echo "$2" >> "$1"; printf %s "$3"`, "sh", k.log, run, k.named}
}

func (k scripted) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `echo all >> "$1"; printf %s "$2"`, "sh", k.log, k.all}
}

func (k scripted) Units(time.Duration, []lang.Unit) *lang.Analysis {
	if k.mapFails {
		return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; exit 1`, "sh", k.log}}
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; printf %s "$2"`, "sh", k.log, cmp.Or(k.cov, covMap)}}
}

func (k scripted) Coverage(_ string, tests []string) ([]string, string) {
	if k.coverageFails {
		return []string{"sh", "-c", `echo "coverage+$2" >> "$1"; exit 1`, "sh", k.log, strings.Join(tests, "+")}, ".todd-cover.out"
	}
	return []string{"sh", "-c", `echo "coverage+$2" >> "$1"; printf %s "$3" > .todd-cover.out`, "sh", k.log, strings.Join(tests, "+"), k.profile}, ".todd-cover.out"
}

// edited says in a script whether the tree has the edit.
const edited = `grep -rqF --include='*_test.go' -- "$2" .`

func (k scripted) Mutation(_ string, funcs []string) ([]string, string) {
	return k.mutation("mutation", funcs), "report.json"
}

// TestsMutation reports as Mutation: the run of only some tests too (#497).
func (k scripted) TestsMutation(_ string, funcs, _ []string, _ time.Duration) ([]string, string) {
	return k.mutation("tests-mutation", funcs), "report.json"
}

func (k scripted) mutation(run string, funcs []string) []string {
	fail := func(b bool) string {
		if b {
			return "1"
		}
		return ""
	}
	script := `if ` + edited + `; then n=after; r=$3; f=$5; else n=before; r=$4; f=$6; fi; echo "$8-$n+$7" >> "$1"; [ -n "$f" ] && exit 1; printf %s "$r" > report.json`
	return []string{"sh", "-c", script, "sh", k.log, mark, k.after, k.before, fail(k.afterFails), fail(k.beforeFails), strings.Join(funcs, "+"), run}
}

func (k scripted) runs(units []lang.Unit) []string {
	script := `log=$1; code=$3; if ` + edited + `; then code=; fi; shift 3; names=
for t in "$@"; do
  names=$names+$t; a=pass; if [ -n "$code" ] && grep -qF -- "$code" calc.go; then a=fail; fi
  printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n{"Action":"%s","Package":"example.com/calc","Test":"%s"}\n' "$t" "$a" "$t"
done
echo "units$names" >> "$log"`
	argv := []string{"sh", "-c", script, "sh", k.log, mark, k.catch}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (k scripted) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

func (k scripted) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

const (
	toyAddLine = "\techo $(($1 + $2))"
	toySubLine = "\techo $(($1 - $2))"
	// toyCalc's first line is outside any function.
	toyCalc  = "# calc\nadd() {\n" + toyAddLine + "\n}\nsub() {\n" + toySubLine + "\n}\n"
	toyTests = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	// toyMark is in every edit: by it the canned runs see the tree after it.
	toyMark  = "should be"
	toyGreen = "pass test_add\n"
	toyRed   = "fail test_add\n"
	toyBuilt = "build-failed calc.toy\n"
	// test_add ran add, test_sub ran sub, each for a millisecond.
	toyCovMap = "ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add\n" +
		"ran calc.toy 5\nran calc.toy 6\nran calc.toy 7\ntook 1000\npass test_sub\n"
	// toyCovE2E is test_add, and test_e2e of package e2e, which ran add too.
	toyCovE2E = "ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add\n" +
		"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_e2e e2e\n"
	toyE2E = ". ../calc.toy\ntest_e2e() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	// toyAddRan: the changed test_add ran add.
	toyAddRan = "add\n"
)

// The edits of toyTests.
var (
	toyReworded  = strings.Replace(toyTests, "= 5 ]", "= 5 ] # should be 5", 1)
	toyMore      = toyTests + "# should be\ntest_more() {\n\t:\n}\n"
	toySeeded    = toyReworded + "seed=1\n"
	toyE2EWorded = strings.Replace(toyE2E, "= 5 ]", "= 5 ] # should be 5", 1)
)

// Mutants of calc.toy: toyAdd in add, toySub in sub, toyOutside in no
// function; toyTwo in other.toy, outside any function; toyGone's file is
// not there, toyTorn's does not parse, toyAstray's diff does not apply.
var (
	toyAdd     = toyRemoved("calc.toy", 3, toyAddLine)
	toySub     = toyRemoved("calc.toy", 6, toySubLine)
	toyOutside = toyRemoved("calc.toy", 1, "# calc")
	toyTwo     = toyRemoved("other.toy", 1, "two=2")
	toyGone    = toyRemoved("gone.toy", 1, "two=2")
	toyTorn    = toyRemoved("torn.toy", 1, "two=2")
	toyAstray  = toyRemoved("calc.toy", 3, "\tnot in calc.toy")
)

// toyRemoved is the mutant toy's mutator reports for removing line of
// file, text.
func toyRemoved(file string, line int, text string) lang.Mutant {
	n := strconv.Itoa(line)
	return lang.Mutant{File: file, Line: line, Mutator: "statement/remove", ID: file + ":" + n, Diff: "@@ -" + n + " +" + n + " @@\n-" + text + "\n+:\n"}
}

// toyReport is toy's mutation report with mutants of kind (killed,
// survived).
func toyReport(kind string, ms ...lang.Mutant) string {
	out := ""
	for _, m := range ms {
		out += kind + " " + m.File + " " + strconv.Itoa(m.Line) + " " + strings.TrimPrefix(strings.Split(m.Diff, "\n")[1], "-") + "\n"
	}
	return out
}

// toyScripted is toy whose runs print canned output instead of running the
// tests: named (or fails, or hangs) for the named tests before the edit,
// all for every test, cov (toyCovMap if empty) for the coverage map,
// profile for the changed tests' coverage run, the mutation reports before
// and after the edit; the ...Fails runs fail. A unit fails before the edit
// if calc.toy lacks the line catch (a mutant of it is in), never after it.
// Each run appends to log: named+ its tests, all, map, coverage+ its
// tests, mutation-before or -after + its functions (tests-mutation- for a
// run of only some tests), units+ its tests.
type toyScripted struct {
	toy.Toy
	named, all, profile, before, after, cov string
	catch                                   string
	namedFails, namedHangs                  bool
	coverageFails, beforeFails              bool
	afterFails, mapFails                    bool
	log                                     string
}

func (toyScripted) Fingerprint() []string { return []string{"echo", "toy"} }

func (k toyScripted) NamedTestsCommand(_ time.Duration, tests []string) []string {
	run := "named+" + strings.Join(slices.Sorted(slices.Values(tests)), "+")
	switch {
	case k.namedFails:
		return []string{"sh", "-c", `echo "$2" >> "$1"; exit 3`, "sh", k.log, run}
	case k.namedHangs:
		return []string{"sh", "-c", `echo "$2" >> "$1"; sleep 5`, "sh", k.log, run}
	}
	return []string{"sh", "-c", `echo "$2" >> "$1"; printf %s "$3"`, "sh", k.log, run, k.named}
}

func (k toyScripted) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `echo all >> "$1"; printf %s "$2"`, "sh", k.log, k.all}
}

func (k toyScripted) Units(time.Duration, []lang.Unit) *lang.Analysis {
	if k.mapFails {
		return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; exit 1`, "sh", k.log}}
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; printf %s "$2"`, "sh", k.log, cmp.Or(k.cov, toyCovMap)}}
}

// ParseUnits is toy's, with a unit's package after its test in its pass
// or fail record ("pass test_e2e e2e"), as Go's map has packages.
func (k toyScripted) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.Toy.ParseUnits(stdout)
	for i, u := range m.Units {
		if name, in, ok := strings.Cut(u.Test, " "); ok {
			m.Units[i].Test, m.Units[i].Package = name, in
			m.Packages[in] = in
		}
	}
	return m, err
}

// UnitResults is toy's, with a unit's package after its test, as in
// ParseUnits.
func (k toyScripted) UnitResults(stdout []byte) map[[2]string]bool {
	out := map[[2]string]bool{}
	for key, pass := range k.Toy.UnitResults(stdout) {
		if name, in, ok := strings.Cut(key[1], " "); ok {
			key = [2]string{in, name}
		}
		out[key] = pass
	}
	return out
}

// ChangedFuncs is toy's, with a source that does not parse an error, as
// Go's is: toy's names the functions it closes.
func (k toyScripted) ChangedFuncs(src []byte, changed map[int]bool) ([]string, error) {
	names, _ := k.Toy.ChangedFuncs(src, changed)
	_, err := k.Shape(src)
	return names, err
}

func (k toyScripted) Coverage(_ string, tests []string) ([]string, string) {
	if k.coverageFails {
		return []string{"sh", "-c", `echo "coverage+$2" >> "$1"; exit 1`, "sh", k.log, strings.Join(tests, "+")}, ".todd-cover.out"
	}
	return []string{"sh", "-c", `echo "coverage+$2" >> "$1"; printf %s "$3" > .todd-cover.out`, "sh", k.log, strings.Join(tests, "+"), k.profile}, ".todd-cover.out"
}

// toyEdited says in a script whether the tree has the edit.
const toyEdited = `grep -rqF --include='*_test.toy' -- "$2" .`

func (k toyScripted) Mutation(_ string, funcs []string) ([]string, string) {
	return k.mutation("mutation", funcs), "report"
}

// TestsMutation reports as Mutation: the run of only some tests too (#497).
func (k toyScripted) TestsMutation(_ string, funcs, _ []string, _ time.Duration) ([]string, string) {
	return k.mutation("tests-mutation", funcs), "report"
}

func (k toyScripted) mutation(run string, funcs []string) []string {
	fail := func(b bool) string {
		if b {
			return "1"
		}
		return ""
	}
	script := `if ` + toyEdited + `; then n=after; r=$3; f=$5; else n=before; r=$4; f=$6; fi; echo "$8-$n+$7" >> "$1"; [ -n "$f" ] && exit 1; printf %s "$r" > report`
	return []string{"sh", "-c", script, "sh", k.log, toyMark, k.after, k.before, fail(k.afterFails), fail(k.beforeFails), strings.Join(funcs, "+"), run}
}

func (k toyScripted) runs(units []lang.Unit) []string {
	script := `log=$1; code=$3; if ` + toyEdited + `; then code=; fi; shift 3; names=
for t in "$@"; do
  names=$names+$t; a=pass; if [ -n "$code" ] && ! grep -qxF -- "$code" calc.toy; then a=fail; fi
  echo "$a $t"
done
echo "units$names" >> "$log"`
	argv := []string{"sh", "-c", script, "sh", k.log, toyMark, k.catch}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (k toyScripted) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

func (k toyScripted) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

// runs are the names of the runs in log, in order; none without it.
func runs(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

// Of: a test edit after which the tests pass is a refactor step if they
// passed before it too and still detect every mutant they detected before.
func TestOf(t *testing.T) {
	for _, c := range []struct {
		name          string
		file, content string
		files         map[string]string // the project, besides calc.toy and calc_test.toy
		dirty         map[string]string // uncommitted
		link          string            // a test file that links nowhere
		repeat        int               // runs, for each order of a map
		k             toyScripted
		hang          bool // the check's deadline is near
		verdict       string
		cause         string
		runs          []string // these runs, unless nil
	}{
		{name: "red before", content: toyReworded, k: toyScripted{named: toyRed}, verdict: "deny", cause: "test-passes", runs: []string{"named+test_add+test_sub"}},
		{name: "amber before", content: toyReworded, k: toyScripted{named: toyBuilt}, verdict: "deny", cause: "test-passes", runs: []string{"named+test_add+test_sub"}},
		{name: "the tests before fail to run", content: toyReworded, k: toyScripted{namedFails: true}, verdict: "deny", cause: "todd-error", runs: []string{"named+test_add+test_sub"}},
		{name: "a dirty test elsewhere runs before too", content: toyMore, dirty: map[string]string{"lib/lib_test.toy": "test_lib() {\n\t:\n}\n"},
			k: toyScripted{named: toyGreen}, verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_lib+test_sub"}},
		{name: "a test file that cannot be read", content: toyReworded, link: "broken_test.toy", verdict: "deny", cause: "todd-error", runs: []string{}},
		{name: "a test file that does not parse", content: toyReworded, files: map[string]string{"bad_test.toy": "test_bad() {\n"}, verdict: "deny", cause: "todd-error", runs: []string{}},
		{name: "an edit that does not parse", content: "test_add() {\n", k: toyScripted{named: toyGreen}, verdict: "deny", cause: "todd-error", runs: []string{"named+test_add+test_sub"}},
		{name: "a package that is not there, production dirty", file: "gone/gone_test.toy", content: ": gone\n", dirty: map[string]string{"calc.toy": toyCalc + "# soon\n"},
			k: toyScripted{named: toyGreen, all: toyGreen}, verdict: "deny", cause: "todd-error", runs: []string{"named+", "all"}},
		{name: "the tests before time out", content: toyReworded, k: toyScripted{namedHangs: true}, hang: true, verdict: "deny", cause: "test-passes"},
		{name: "a dirty production file runs every test", content: toyReworded, dirty: map[string]string{"calc.toy": toyCalc + "# soon\n"},
			k: toyScripted{named: toyGreen, all: toyRed}, verdict: "deny", cause: "test-passes", runs: []string{"named+", "all"}},
		{name: "no test before", file: "lib/lib_test.toy", content: "test_lib() {\n\t:\n}\n",
			files: map[string]string{"lib/lib.toy": ": lib\n"}, verdict: "allow", cause: "refactor", runs: []string{}},
		{name: "a package that is not there", file: "gone/gone_test.toy", content: ": gone\n", verdict: "deny", cause: "todd-error", runs: []string{}},
		{name: "only tests added", content: toyMore, k: toyScripted{named: toyGreen}, verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_sub"}},
		{name: "the coverage run fails", content: toyReworded, k: toyScripted{named: toyGreen, coverageFails: true}, verdict: "deny", cause: "todd-error", runs: []string{"named+test_add+test_sub", "coverage+test_add"}},
		{name: "nothing missed after", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived")},
			verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_sub", "coverage+test_add", "map", "tests-mutation-after+add"}},
		{name: "missed, not detected before", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd), before: toyReport("killed")},
			verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_sub", "coverage+test_add", "map", "tests-mutation-after+add", "tests-mutation-before+add"}},
		{name: "missed, detected before and again", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd), before: toyReport("killed", toyAdd), catch: toyAddLine},
			verdict: "deny", cause: "test-weakened"},
		// A lost mutant runs again through todd's own runs (#410): mutago
		// counts a mutant that timed out as killed. One the old tests don't
		// catch is no loss; one whose run can't be judged is a problem.
		{name: "missed, detected before but not again", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd), before: toyReport("killed", toyAdd)},
			verdict: "allow", cause: "refactor"},
		{name: "missed, detected before, its run again fails", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAstray), before: toyReport("killed", toyAstray)},
			verdict: "deny", cause: "todd-error"},
		{name: "missed outside any function", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyOutside), before: toyReport("killed")},
			verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_sub", "coverage+test_add", "map", "tests-mutation-after+add", "mutation-before+"}},
		{name: "missed outside any function in another file", content: toyReworded, files: map[string]string{"other.toy": "two=2\n", "neg.toy": "neg() {\n\techo $((-$1))\n}\n"},
			k:       toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd, toyTwo, toyRemoved("neg.toy", 2, "\techo $((-$1))")), before: toyReport("killed")},
			verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_sub", "coverage+test_add", "map", "tests-mutation-after+add", "mutation-before+"}, repeat: 20},
		{name: "a missed mutant's file is gone", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyGone)}, verdict: "deny", cause: "todd-error"},
		{name: "a missed mutant's file does not parse", content: toyReworded, files: map[string]string{"torn.toy": "add() {\n"},
			k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyTorn), before: toyReport("killed")}, verdict: "deny", cause: "todd-error"},
		{name: "a package of only tests: lost", file: "e2e/e2e_test.toy", content: toyE2EWorded, files: map[string]string{"e2e/e2e_test.toy": toyE2E, "e2e/README": "end to end\n"},
			k: toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived", toyAdd), catch: toyAddLine}, verdict: "deny", cause: "test-weakened"},
		{name: "a package of only tests: not detected before", file: "e2e/e2e_test.toy", content: toyE2EWorded, files: map[string]string{"e2e/e2e_test.toy": toyE2E, "e2e/README": "end to end\n"},
			k: toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived", toyAdd)}, verdict: "allow", cause: "refactor"},
		{name: "a package of only tests: the map fails", file: "e2e/e2e_test.toy", content: toyE2EWorded, files: map[string]string{"e2e/e2e_test.toy": toyE2E},
			k: toyScripted{named: toyGreen, mapFails: true}, verdict: "deny", cause: "todd-error", runs: []string{"named+test_e2e", "map"}},
		{name: "a package of only tests: the run fails", file: "e2e/e2e_test.toy", content: toyE2EWorded, files: map[string]string{"e2e/e2e_test.toy": toyE2E},
			k: toyScripted{named: toyGreen, cov: toyCovE2E, afterFails: true}, verdict: "deny", cause: "todd-error"},
		{name: "the tests ran only other packages' code", content: toyReworded, k: toyScripted{named: toyGreen, profile: "", after: toyReport("survived", toyAdd), catch: toyAddLine},
			verdict: "deny", cause: "test-weakened"},
		{name: "missed in two functions", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd, toySub), before: toyReport("killed")},
			verdict: "allow", cause: "refactor"},
		{name: "the run before fails", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd), beforeFails: true},
			verdict: "deny", cause: "todd-error"},
		{name: "the run after fails", content: toyReworded, k: toyScripted{named: toyGreen, profile: toyAddRan, afterFails: true},
			verdict: "deny", cause: "todd-error"},
		{name: "more than tests changed: the whole package", content: toySeeded, k: toyScripted{named: toyGreen, after: toyReport("survived")},
			verdict: "allow", cause: "refactor", runs: []string{"named+test_add+test_sub", "mutation-after+"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for range max(c.repeat, 1) {
				t.Setenv("XDG_CACHE_HOME", t.TempDir())
				files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
				for f, src := range c.files {
					files[f] = src
				}
				root := fixture.Committed(t, files)
				for f, src := range c.dirty {
					fixture.WriteFile(t, filepath.Join(root, f), src)
				}
				if c.link != "" {
					if err := os.Symlink("nowhere", filepath.Join(root, c.link)); err != nil {
						t.Fatal(err)
					}
				}
				k := c.k
				k.log = filepath.Join(t.TempDir(), "runs")
				cfg := runner.LoadConfig()
				cfg.TestTimeout = 10 * time.Second
				cfg.Base = "HEAD"
				if c.hang {
					cfg.Until = time.Now().Add(time.Second)
				}
				file := c.file
				if file == "" {
					file = "calc_test.toy"
				}

				got := Of(k, cfg, root, file, c.content)

				ran := runs(t, k.log)
				if got.Verdict != c.verdict || got.Cause != c.cause || c.runs != nil && !slices.Equal(ran, c.runs) {
					t.Errorf("got %s %q (%s), runs %v; want %s %q, runs %v", got.Verdict, got.Cause, got.Reason, ran, c.verdict, c.cause, c.runs)
				}
			}
		})
	}
}
