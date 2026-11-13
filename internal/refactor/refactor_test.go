package refactor

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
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
		files         map[string]string // the project, besides calc.go and calc_test.go
		dirty         map[string]string // uncommitted
		link          string            // a test file that links nowhere
		repeat        int               // runs, for each order of a map
		k             scripted
		hang          bool // the check's deadline is near
		verdict       string
		cause         string
		runs          []string // these runs, unless nil
	}{
		{name: "red before", content: reworded, k: scripted{named: red}, verdict: "deny", cause: "test-passes", runs: []string{"named+TestAdd+TestSub"}},
		{name: "amber before", content: reworded, k: scripted{named: built}, verdict: "deny", cause: "test-passes", runs: []string{"named+TestAdd+TestSub"}},
		{name: "the tests before fail to run", content: reworded, k: scripted{namedFails: true}, verdict: "deny", cause: "todd-error", runs: []string{"named+TestAdd+TestSub"}},
		{name: "a dirty test elsewhere runs before too", content: more, dirty: map[string]string{"lib/lib_test.go": "package lib\n\nimport \"testing\"\n\nfunc TestLib(t *testing.T) {}\n"},
			k: scripted{named: green}, verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestLib+TestSub"}},
		{name: "a test file that cannot be read", content: reworded, link: "broken_test.go", verdict: "deny", cause: "todd-error", runs: []string{}},
		{name: "a test file that does not parse", content: reworded, files: map[string]string{"bad_test.go": "package calc\n\nfunc ("}, verdict: "deny", cause: "todd-error", runs: []string{}},
		{name: "an edit that does not parse", content: "package calc\n\nfunc (", k: scripted{named: green}, verdict: "deny", cause: "todd-error", runs: []string{"named+TestAdd+TestSub"}},
		{name: "a package that is not there, production dirty", file: "gone/gone_test.go", content: "package gone\n", dirty: map[string]string{"calc.go": calc + "\n// soon\n"},
			k: scripted{named: green, all: green}, verdict: "deny", cause: "todd-error", runs: []string{"named+", "all"}},
		{name: "the tests before time out", content: reworded, k: scripted{namedHangs: true}, hang: true, verdict: "deny", cause: "test-passes"},
		{name: "a dirty production file runs every test", content: reworded, dirty: map[string]string{"calc.go": calc + "\n// soon\n"},
			k: scripted{named: green, all: red}, verdict: "deny", cause: "test-passes", runs: []string{"named+", "all"}},
		{name: "no test before", file: "lib/lib_test.go", content: "package lib\n\nimport \"testing\"\n\nfunc TestLib(t *testing.T) {}\n",
			files: map[string]string{"lib/lib.go": "package lib\n"}, verdict: "allow", cause: "refactor", runs: []string{}},
		{name: "a package that is not there", file: "gone/gone_test.go", content: "package gone\n", verdict: "deny", cause: "todd-error", runs: []string{}},
		{name: "only tests added", content: more, k: scripted{named: green}, verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestSub"}},
		{name: "the coverage run fails", content: reworded, k: scripted{named: green, coverageFails: true}, verdict: "deny", cause: "todd-error", runs: []string{"named+TestAdd+TestSub", "coverage+TestAdd"}},
		{name: "nothing missed after", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped")},
			verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestSub", "coverage+TestAdd", "map", "tests-mutation-after+Add"}},
		{name: "missed, not detected before", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", add), before: report(t, "killed")},
			verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestSub", "coverage+TestAdd", "map", "tests-mutation-after+Add", "tests-mutation-before+Add"}},
		{name: "missed, detected before and again", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", add), before: report(t, "killed", add), catch: "a - b"},
			verdict: "deny", cause: "test-weakened"},
		// A lost mutant runs again through todd's own runs (#410): mutago
		// counts a mutant that timed out as killed. One the old tests don't
		// catch is no loss; one whose run can't be judged is a problem.
		{name: "missed, detected before but not again", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", add), before: report(t, "killed", add)},
			verdict: "allow", cause: "refactor"},
		{name: "missed, detected before, its run again fails", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", astray), before: report(t, "killed", astray)},
			verdict: "deny", cause: "todd-error"},
		{name: "missed outside any function", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", outside), before: report(t, "killed")},
			verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestSub", "coverage+TestAdd", "map", "tests-mutation-after+Add", "mutation-before+"}},
		{name: "missed outside any function in another file", content: reworded, files: map[string]string{"other.go": "package calc\n\nvar two = 2\n", "sub.go": "package calc\n\nfunc Neg(a int) int {\n\treturn -a\n}\n"},
			k:       scripted{named: green, profile: addRan, after: report(t, "escaped", add, two, lang.Mutant{File: "sub.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn -a\n+\treturn a\n"}), before: report(t, "killed")},
			verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestSub", "coverage+TestAdd", "map", "tests-mutation-after+Add", "mutation-before+"}, repeat: 20},
		{name: "a missed mutant's file is gone", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", gone)}, verdict: "deny", cause: "todd-error"},
		{name: "a missed mutant's file does not parse", content: reworded, files: map[string]string{"torn.go": "package calc\n\nfunc ("},
			k: scripted{named: green, profile: addRan, after: report(t, "escaped", torn), before: report(t, "killed")}, verdict: "deny", cause: "todd-error"},
		{name: "a package of only tests: lost", file: "e2e/e2e_test.go", content: e2eWorded, files: map[string]string{"e2e/e2e_test.go": e2e, "e2e/README": "end to end\n"},
			k: scripted{named: green, cov: covE2E, after: report(t, "escaped", add), catch: "a - b"}, verdict: "deny", cause: "test-weakened"},
		{name: "a package of only tests: not detected before", file: "e2e/e2e_test.go", content: e2eWorded, files: map[string]string{"e2e/e2e_test.go": e2e, "e2e/README": "end to end\n"},
			k: scripted{named: green, cov: covE2E, after: report(t, "escaped", add)}, verdict: "allow", cause: "refactor"},
		{name: "a package of only tests: the map fails", file: "e2e/e2e_test.go", content: e2eWorded, files: map[string]string{"e2e/e2e_test.go": e2e},
			k: scripted{named: green, mapFails: true}, verdict: "deny", cause: "todd-error", runs: []string{"named+TestE2E", "map"}},
		{name: "a package of only tests: the run fails", file: "e2e/e2e_test.go", content: e2eWorded, files: map[string]string{"e2e/e2e_test.go": e2e},
			k: scripted{named: green, cov: covE2E, afterFails: true}, verdict: "deny", cause: "todd-error"},
		{name: "the tests ran only other packages' code", content: reworded, k: scripted{named: green, profile: "mode: set\n", after: report(t, "escaped", add), catch: "a - b"},
			verdict: "deny", cause: "test-weakened"},
		{name: "missed in two functions", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", add, sub), before: report(t, "killed")},
			verdict: "allow", cause: "refactor"},
		{name: "the run before fails", content: reworded, k: scripted{named: green, profile: addRan, after: report(t, "escaped", add), beforeFails: true},
			verdict: "deny", cause: "todd-error"},
		{name: "the run after fails", content: reworded, k: scripted{named: green, profile: addRan, afterFails: true},
			verdict: "deny", cause: "todd-error"},
		{name: "more than tests changed: the whole package", content: seeded, k: scripted{named: green, after: report(t, "escaped")},
			verdict: "allow", cause: "refactor", runs: []string{"named+TestAdd+TestSub", "mutation-after+"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for range max(c.repeat, 1) {
				t.Setenv("XDG_CACHE_HOME", t.TempDir())
				files := map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests}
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
					file = "calc_test.go"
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
