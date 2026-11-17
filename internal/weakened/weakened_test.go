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
	addRan := toyUnit("test_add", false, toyLines(1, 3))
	subRan := toyUnit("test_sub", false, toyLines(4, 6), lang.Block{File: "calc_test.toy", From: 9, To: 9})
	catches := map[string]string{"test_add": toyAddLine, "test_sub": toySubLine}
	passes := func(tests ...string) map[[2]string]bool {
		m := map[[2]string]bool{}
		for _, t := range tests {
			m[[2]string{toyPkg, t}] = true
		}
		return m
	}
	for _, c := range []struct {
		name          string
		content       string
		after         map[[2]string]bool
		k             toyCanned
		touched, lost []string
		problem       bool
		quiet         bool     // nothing runs
		runs          []string // these runs, unless nil
	}{
		{name: "no test changed", content: toyCommentary, after: passes("test_add", "test_sub"), quiet: true},
		{name: "changed test fails after", content: toyWeakAdd, after: map[[2]string]bool{{toyPkg, "test_add"}: false}, quiet: true},
		{name: "weakened", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catchAfter: map[string]string{"test_sub": toySubLine}},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		// A catch before the edit counts only once confirmed alone (Q89, #549).
		{name: "weakened, but caught by chance before", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catchAfter: map[string]string{"test_sub": toySubLine}, once: "once"},
			touched: []string{"test_add"}},
		{name: "still caught", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catchAfter: catches},
			touched: []string{"test_add"}},
		{name: "the changed tests first", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "both ran add", catchAfter: catches},
			touched: []string{"test_add"},
			runs:    []string{"map", "list", "units+test_add", "units+test_add", "map", "units+test_add", "units+test_add"}},
		{name: "another test catches it", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "both ran add", catchAfter: map[string]string{"test_sub": toyAddLine}},
			touched: []string{"test_add"}},
		{name: "a failed test runs no line", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "sub failed", catchAfter: map[string]string{"test_sub": toyAddLine}},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "no passing test runs its line", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "add ran nothing", catchAfter: catches},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "not caught before", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catch: map[string]string{"test_sub": toySubLine}},
			touched: []string{"test_add"}},
		{name: "only the code the changed tests ran", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catch: map[string]string{"test_add": toyAddLine + "\n" + toySubLine, "test_sub": toySubLine}},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "deleted test", content: toyNoAdd, after: passes("test_sub"),
			k:       toyCanned{after: "sub ran", catchAfter: catches},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "deleted test, another test catches it", content: toyNoAdd, after: passes("test_sub"),
			k:       toyCanned{after: "sub ran add", catchAfter: map[string]string{"test_sub": toyAddLine}},
			touched: []string{"test_add"}},
		{name: "deleted test failed before", content: toyNoAdd, after: passes("test_sub"),
			k: toyCanned{before: "add failed"}},
		{name: "changed helper", content: toyHelper, after: passes("test_add", "test_sub"),
			k:       toyCanned{after: "ran", catchAfter: map[string]string{"test_add": toyAddLine}},
			touched: []string{"test_sub"}, lost: []string{toySub.ID}},
		{name: "map fails on a failed build", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{mapFails: true, dirty: toyBroken}},
		{name: "map fails", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{mapFails: true, dirty: toyGreen}, problem: true},
		{name: "list fails", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{listFails: true}, touched: []string{"test_add"}, problem: true},
		{name: "mutant does not apply", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{list: "bad"}, touched: []string{"test_add"}, problem: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			covs := map[string]string{
				"":                toyCoverage(addRan, subRan),
				"ran":             toyCoverage(addRan, subRan),
				"both ran add":    toyCoverage(addRan, toyUnit("test_sub", false, toyLines(1, 6))),
				"sub failed":      toyCoverage(addRan, toyUnit("test_sub", true)),
				"add ran nothing": toyCoverage(toyUnit("test_add", false), subRan),
				"sub ran":         toyCoverage(subRan),
				"sub ran add":     toyCoverage(toyUnit("test_sub", false, toyLines(1, 6))),
				"add failed":      toyCoverage(toyUnit("test_add", true, toyLines(1, 3)), subRan),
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
			k.list = map[string]string{"": toyListed(toyAdd, toySub), "bad": toyListed(toyBad)}[k.list]

			touched, lost, problem := Of(k, cfg, root, "calc_test.toy", c.content, judge.State{Result: lang.Red, Units: c.after})

			slices.Sort(touched)
			ran := runs(t, log)
			if !slices.Equal(touched, c.touched) || !slices.Equal(ids(lost), c.lost) || (problem != "") != c.problem || c.quiet && ran != nil || c.runs != nil && !slices.Equal(ran, c.runs) {
				t.Errorf("got %v %v %q, runs %v; want %v %v, problem %v, quiet %v, runs %v", touched, ids(lost), problem, ran, c.touched, c.lost, c.problem, c.quiet, c.runs)
			}
		})
	}
}
