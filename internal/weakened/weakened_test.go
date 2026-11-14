package weakened

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

const (
	calc = "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	// TestSub runs the helper two, on line 17.
	test   = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, two()) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n\nfunc two() int { return 2 }\n"
	module = "module example.com/calc\n\ngo 1.24\n"
	// mark is in every edit: by it the canned runs see the tree after it.
	mark   = "// edited"
	edited = mark + "\n"
	pkg    = "example.com/calc"
	green  = `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}` + "\n" + `{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}` + "\n"
	broken = `{"Action":"fail","Package":"example.com/calc","FailedBuild":"example.com/calc"}` + "\n"
)

var (
	add = lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a * b\n", ID: "add"}
	sub = lang.Mutant{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "@@ -8 +8 @@\n-\treturn a - b\n+\treturn a / b\n", ID: "sub"}
	// bad does not apply: line 4 is not its line.
	bad = lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn b + a\n+\treturn b * a\n", ID: "bad"}
)

// The edits of test.
var (
	weakAdd    = strings.Replace(test, "!= 5", "== 0", 1) + edited
	noAdd      = strings.Replace(test, "func TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\n", "", 1) + edited
	helper     = strings.Replace(test, "return 2", "return 1 + 1", 1) + edited
	commentary = test + edited
)

// unit is a unit of calc that ran blocks.
func unit(test string, failed bool, blocks ...lang.Block) lang.Unit {
	return lang.Unit{Package: pkg, Test: test, Failed: failed, Ran: blocks}
}

// lines is a block of calc.go.
func lines(from, to int) lang.Block { return lang.Block{File: "calc.go", From: from, To: to} }

// coverage is the map of units, as the Go adapter prints it.
func coverage(t *testing.T, units ...lang.Unit) string {
	t.Helper()
	b, err := json.Marshal(lang.CoverageMap{Units: units, Packages: map[string]string{pkg: "."}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// listed is mutago's report listing mutants.
func listed(t *testing.T, ms ...lang.Mutant) string {
	t.Helper()
	type mutator struct {
		MutatorName, OriginalFilePath string
		OriginalStartLine             int
	}
	type entry struct {
		Mutator  mutator
		Diff, ID string
	}
	var r struct{ Killed []entry }
	for _, m := range ms {
		r.Killed = append(r.Killed, entry{mutator{m.Mutator, m.File, m.Line}, m.Diff, m.ID})
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// canned is Go whose runs print canned output instead of running a
// toolchain. A tree after the edit has edited in calc_test.go. before and
// after are its coverage maps (mapFails: none), list the mutants mutago
// lists; a unit fails if calc.go has one of the lines (newline-separated)
// that catch (before the edit) or catchAfter names for its test; with once
// (a file) set, a catch before the edit happens only the first time, by
// chance. Each run appends its name to log: map, list, dirty, units+ its
// tests (units+TestAdd).
type canned struct {
	golang.Go
	before, after, list, dirty string
	catch, catchAfter          map[string]string
	mapFails, listFails        bool
	log, once                  string
}

func (k canned) Units(time.Duration, []lang.Unit) *lang.Analysis {
	if k.mapFails {
		return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; exit 1`, "sh", k.log}}
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; if grep -qF -- "$2" calc_test.go; then printf %s "$3"; else printf %s "$4"; fi`, "sh", k.log, mark, k.after, k.before}}
}

func (k canned) MutantList(string, []string) ([]string, string) {
	if k.listFails {
		return []string{"sh", "-c", `echo list >> "$1"; exit 1`, "sh", k.log}, "report.json"
	}
	return []string{"sh", "-c", `echo list >> "$1"; printf %s "$2" > report.json`, "sh", k.log, k.list}, "report.json"
}

func (k canned) NamedTestsCommand(time.Duration, []string) []string {
	return []string{"sh", "-c", `echo dirty >> "$1"; printf %s "$2"`, "sh", k.log, k.dirty}
}

const unitsScript = `log=$1; after=; if grep -qF -- "$2" calc_test.go; then after=1; fi; once=$3; shift 3; names=
while [ $# -gt 0 ]; do
  t=$1; code=$2; [ -n "$after" ] && code=$3; shift 3; names=$names+$t
  a=pass; if [ -n "$code" ] && grep -qF -- "$code" calc.go; then a=fail; fi
  if [ "$a" = fail ] && [ -z "$after" ] && [ -n "$once" ]; then if [ -e "$once" ]; then a=pass; else touch "$once"; fi; fi
  printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n{"Action":"%s","Package":"example.com/calc","Test":"%s"}\n' "$t" "$a" "$t"
done
echo "units$names" >> "$log"`

func (k canned) runs(units []lang.Unit) []string {
	argv := []string{"sh", "-c", unitsScript, "sh", k.log, mark, k.once}
	for _, u := range units {
		argv = append(argv, u.Test, k.catch[u.Test], k.catchAfter[u.Test])
	}
	return argv
}

func (k canned) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

func (k canned) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

// project is a committed calc project, with its own cache dir, and the log
// its runs append to.
func project(t *testing.T) (root, log string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": test})
	return root, filepath.Join(t.TempDir(), "runs")
}

func config() runner.Config {
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	return c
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

func ids(ms []lang.Mutant) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.ID)
	}
	slices.Sort(out)
	return out
}

// Of: the changed tests that still pass, and the mutants of the code they
// ran that they caught before the edit and no passing test catches after it.
func TestOf(t *testing.T) {
	addRan := unit("TestAdd", false, lines(3, 5))
	subRan := unit("TestSub", false, lines(7, 9), lang.Block{File: "calc_test.go", From: 17, To: 17})
	catches := map[string]string{"TestAdd": "a * b", "TestSub": "a / b"}
	passes := func(tests ...string) map[[2]string]bool {
		m := map[[2]string]bool{}
		for _, t := range tests {
			m[[2]string{pkg, t}] = true
		}
		return m
	}
	for _, c := range []struct {
		name          string
		content       string
		after         map[[2]string]bool
		k             canned
		touched, lost []string
		problem       bool
		quiet         bool     // nothing runs
		runs          []string // these runs, unless nil
	}{
		{name: "no test changed", content: commentary, after: passes("TestAdd", "TestSub"), quiet: true},
		{name: "changed test fails after", content: weakAdd, after: map[[2]string]bool{{pkg, "TestAdd"}: false}, quiet: true},
		{name: "weakened", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "ran", catchAfter: map[string]string{"TestSub": "a / b"}},
			touched: []string{"TestAdd"}, lost: []string{"add"}},
		// A catch before the edit counts only once confirmed alone (Q89, #549).
		{name: "weakened, but caught by chance before", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "ran", catchAfter: map[string]string{"TestSub": "a / b"}, once: "once"},
			touched: []string{"TestAdd"}},
		{name: "still caught", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "ran", catchAfter: catches},
			touched: []string{"TestAdd"}},
		{name: "the changed tests first", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "both ran add", catchAfter: catches},
			touched: []string{"TestAdd"},
			runs:    []string{"map", "list", "units+TestAdd", "units+TestAdd", "map", "units+TestAdd", "units+TestAdd"}},
		{name: "another test catches it", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "both ran add", catchAfter: map[string]string{"TestSub": "a * b"}},
			touched: []string{"TestAdd"}},
		{name: "a failed test runs no line", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "sub failed", catchAfter: map[string]string{"TestSub": "a * b"}},
			touched: []string{"TestAdd"}, lost: []string{"add"}},
		{name: "no passing test runs its line", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "add ran nothing", catchAfter: catches},
			touched: []string{"TestAdd"}, lost: []string{"add"}},
		{name: "not caught before", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "ran", catch: map[string]string{"TestSub": "a / b"}},
			touched: []string{"TestAdd"}},
		{name: "only the code the changed tests ran", content: weakAdd, after: passes("TestAdd"),
			k:       canned{after: "ran", catch: map[string]string{"TestAdd": "a * b\na / b", "TestSub": "a / b"}},
			touched: []string{"TestAdd"}, lost: []string{"add"}},
		{name: "deleted test", content: noAdd, after: passes("TestSub"),
			k:       canned{after: "sub ran", catchAfter: catches},
			touched: []string{"TestAdd"}, lost: []string{"add"}},
		{name: "deleted test, another test catches it", content: noAdd, after: passes("TestSub"),
			k:       canned{after: "sub ran add", catchAfter: map[string]string{"TestSub": "a * b"}},
			touched: []string{"TestAdd"}},
		{name: "deleted test failed before", content: noAdd, after: passes("TestSub"),
			k: canned{before: "add failed"}},
		{name: "changed helper", content: helper, after: passes("TestAdd", "TestSub"),
			k:       canned{after: "ran", catchAfter: map[string]string{"TestAdd": "a * b"}},
			touched: []string{"TestSub"}, lost: []string{"sub"}},
		{name: "map fails on a failed build", content: weakAdd, after: passes("TestAdd"),
			k: canned{mapFails: true, dirty: broken}},
		{name: "map fails", content: weakAdd, after: passes("TestAdd"),
			k: canned{mapFails: true, dirty: green}, problem: true},
		{name: "list fails", content: weakAdd, after: passes("TestAdd"),
			k: canned{listFails: true}, touched: []string{"TestAdd"}, problem: true},
		{name: "mutant does not apply", content: weakAdd, after: passes("TestAdd"),
			k: canned{list: "bad"}, touched: []string{"TestAdd"}, problem: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := project(t)
			covs := map[string]string{
				"":                coverage(t, addRan, subRan),
				"ran":             coverage(t, addRan, subRan),
				"both ran add":    coverage(t, addRan, unit("TestSub", false, lines(3, 9))),
				"sub failed":      coverage(t, addRan, unit("TestSub", true)),
				"add ran nothing": coverage(t, unit("TestAdd", false), subRan),
				"sub ran":         coverage(t, subRan),
				"sub ran add":     coverage(t, unit("TestSub", false, lines(3, 9))),
				"add failed":      coverage(t, unit("TestAdd", true, lines(3, 5)), subRan),
			}
			k := c.k
			k.log = log
			cfg := config()
			if k.once != "" { // by chance: with a store, whose catch must not stand either
				k.once = filepath.Join(t.TempDir(), k.once)
				cfg.Cache, cfg.Outcomes = t.TempDir(), &runner.OutcomeCache{Lang: k, Root: root}
			}
			k.before, k.after = covs[k.before], covs[k.after]
			if k.catch == nil {
				k.catch = catches
			}
			k.list = map[string]string{"": listed(t, add, sub), "bad": listed(t, bad)}[k.list]

			touched, lost, problem := Of(k, cfg, root, "calc_test.go", c.content, judge.State{Result: lang.Red, Units: c.after})

			slices.Sort(touched)
			ran := runs(t, log)
			if !slices.Equal(touched, c.touched) || !slices.Equal(ids(lost), c.lost) || (problem != "") != c.problem || c.quiet && ran != nil || c.runs != nil && !slices.Equal(ran, c.runs) {
				t.Errorf("got %v %v %q, runs %v; want %v %v, problem %v, quiet %v, runs %v", touched, ids(lost), problem, ran, c.touched, c.lost, c.problem, c.quiet, c.runs)
			}
		})
	}
}
