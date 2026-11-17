package result

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// go test -json output of package example.com/calc.
const (
	green  = `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}` + "\n" + `{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}` + "\n"
	red    = `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}` + "\n" + `{"Action":"fail","Package":"example.com/calc","Test":"TestAdd"}` + "\n"
	broken = `{"Action":"fail","Package":"example.com/calc","FailedBuild":"example.com/calc"}` + "\n"
	none   = `{"Action":"pass","Package":"example.com/calc"}` + "\n"
	// The coverage map of the tree: TestAdd ran Add, no test ran Zero.
	covMap = `{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Ran":[{"File":"calc.go","From":3,"To":5}]}],"Packages":{"example.com/calc":"."}}`
	deps   = `{"ImportPath":"example.com/calc","Match":["./..."]}`
)

// canned is Go whose runs print canned output instead of running a
// toolchain. Each run appends its name to log: dirty for the dirty tests,
// all for every test, units for some, map for the coverage map, deps for
// the package list.
type canned struct {
	golang.Go
	dirty, all, units, cov string
	depsFail               bool
	log                    string
}

func (k canned) print(run, out string) []string {
	return []string{"sh", "-c", `echo "$1" >> "$2"; printf %s "$3"`, "sh", run, k.log, out}
}

func (k canned) NamedTestsCommand(time.Duration, []string) []string { return k.print("dirty", k.dirty) }
func (k canned) TestCommand(time.Duration) []string                 { return k.print("all", k.all) }
func (k canned) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.print("units", k.units)
}
func (k canned) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.print("units", k.units)
}
func (k canned) DepsCommand() []string {
	if k.depsFail {
		return []string{"sh", "-c", `echo deps >> "$1"; exit 1`, "sh", k.log}
	}
	return k.print("deps", deps)
}
func (k canned) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: k.print("map", k.cov)}
}

// toy's run records of the calc project.
const (
	toyGreen  = "pass test_add\n"
	toyRed    = "fail test_add\n"
	toyBroken = "build-failed calc.toy\n"
	toyNone   = ""
	// The coverage map of the tree: test_add ran add, no test ran zero.
	toyCovMap = "ran calc.toy 1\nran calc.toy 2\nran calc.toy 3\npass test_add\n"
	// toyNoMap is a run that builds no map.
	toyNoMap = toyBroken
)

// toyCanned is toy whose runs print canned output instead of running the
// tests. Each run appends its name to log: dirty for the dirty tests, all
// for every test, units for some, map for the coverage map, deps for the
// package list.
type toyCanned struct {
	toy.Toy
	dirty, all, units, cov string
	depsFail               bool
	log                    string
}

func (k toyCanned) print(run, out string) []string {
	return []string{"sh", "-c", `echo "$1" >> "$2"; printf %s "$3"`, "sh", run, k.log, out}
}

func (k toyCanned) NamedTestsCommand(time.Duration, []string) []string {
	return k.print("dirty", k.dirty)
}
func (k toyCanned) TestCommand(time.Duration) []string { return k.print("all", k.all) }
func (k toyCanned) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.print("units", k.units)
}
func (k toyCanned) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.print("units", k.units)
}
func (k toyCanned) DepsCommand() []string {
	if k.depsFail {
		return []string{"sh", "-c", `echo deps >> "$1"; exit 1`, "sh", k.log}
	}
	return k.print("deps", "")
}
func (k toyCanned) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: k.print("map", k.cov)}
}

// ParseUnits is toy's, with a unit's package after its test in its pass
// or fail record ("pass test_add other"), as Go's map has packages.
func (k toyCanned) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.Toy.ParseUnits(stdout)
	for i, u := range m.Units {
		if name, in, ok := strings.Cut(u.Test, " "); ok {
			m.Units[i].Test, m.Units[i].Package = name, in
			m.Packages[in] = in
		}
	}
	return m, err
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

const (
	calc   = "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	sub    = "package calc\n\nfunc Add(a, b int) int {\n\treturn a - b\n}\n"
	swap   = "package calc\n\nfunc Add(a, b int) int {\n\treturn b + a\n}\n"
	broke  = "package calc\n\nfunc Add(\n"
	zero   = "package calc\n\nfunc Zero() int { return 0 }\n"
	test   = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	module = "module example.com/calc\n\ngo 1.24\n"
)

// project is a committed calc project, with its own cache dir, and the log
// its runs append to.
func project(t *testing.T) (root, log string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "zero.go": zero, "calc_test.go": test})
	return root, filepath.Join(t.TempDir(), "runs")
}

const (
	toyCalc  = "add() {\n\techo $(($1 + $2))\n}\n"
	toySub   = "add() {\n\techo $(($1 - $2))\n}\n"
	toySwap  = "add() {\n\techo $(($2 + $1))\n}\n"
	toyBroke = "add() {\n"
	toyZero  = "zero() {\n\techo 0\n}\n"
	toyTest  = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	// toyMore is toyTest with one more test.
	toyMore = toyTest + "test_more() {\n\t:\n}\n"
)

// toyProject is a committed calc project, with its own cache dir, and the
// log its runs append to.
func toyProject(t *testing.T) (root, log string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyTest})
	return root, filepath.Join(t.TempDir(), "runs")
}

func config() runner.Config {
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	return c
}

// The result of a tree with an edit's files set: the dirty tests run first;
// red there (unless affected), a failed build (unless affected), or green
// with only tests changed is the answer. Otherwise every test runs (no map
// of HEAD) and the first final run settles it: red dirty tests, a failed
// build; else the last run.
func TestState(t *testing.T) {
	for _, c := range []struct {
		name       string
		files      map[string]string
		affected   bool
		dirty, all string
		result     lang.Result
		cause      string
		runs       []string
	}{
		{"red dirty tests", map[string]string{"calc.toy": toySub}, false, toyRed, toyGreen, lang.Red, "", []string{"dirty"}},
		{"red dirty tests, affected too", map[string]string{"calc.toy": toySub}, true, toyRed, toyGreen, lang.Red, "", []string{"dirty", "all"}},
		{"green test edit", map[string]string{"calc_test.toy": toyMore}, false, toyGreen, toyRed, lang.Green, "", []string{"dirty"}},
		{"green dirty tests, red affected", map[string]string{"calc.toy": toySwap}, false, toyGreen, toyRed, lang.Red, "", []string{"dirty", "all"}},
		{"green", map[string]string{"calc.toy": toySwap}, false, toyGreen, toyGreen, lang.Green, "", []string{"dirty", "all"}},
		{"failed build", map[string]string{"calc.toy": toyBroke}, false, toyBroken, toyGreen, lang.Amber, "compile-error", []string{"dirty"}},
		{"failed build, affected too", map[string]string{"calc.toy": toyBroke}, true, toyBroken, toyRed, lang.Amber, "compile-error", []string{"dirty", "all"}},
		{"red dirty tests, affected too, test edit", map[string]string{"calc_test.toy": toyMore}, true, toyRed, toyGreen, lang.Red, "", []string{"dirty", "all"}},
		{"no test anywhere", map[string]string{"calc.toy": toySwap}, false, toyNone, toyNone, lang.Amber, "zero-tests", []string{"dirty", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			l := toyCanned{dirty: c.dirty, all: c.all, log: log}

			s, problem := State(l, config(), root, c.files, c.affected)

			if got := runs(t, log); problem != "" || s.Result != c.result || s.Cause != c.cause || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q %q, runs %v; want %v %q, runs %v", s.Result, s.Cause, problem, got, c.result, c.cause, c.runs)
			}
		})
	}
}

// Each unit that ran says whether it passed, from every run.
func TestStateUnits(t *testing.T) {
	root, log := toyProject(t)
	other := strings.ReplaceAll(toyGreen, "test_add", "test_zero")
	l := toyCanned{dirty: toyRed, all: other, log: log}

	s, _ := State(l, config(), root, map[string]string{"calc.toy": toySub}, true)

	want := map[[2]string]bool{{".", "test_add"}: false, {".", "test_zero"}: true}
	if len(s.Units) != len(want) || s.Units[[2]string{".", "test_add"}] || !s.Units[[2]string{".", "test_zero"}] {
		t.Errorf("units %v, want %v", s.Units, want)
	}
}

// With a map of HEAD only the affected tests run: none when the edit
// changes code no test ran, and every test when none of the affected
// tests is left (#277).
func TestStateAffected(t *testing.T) {
	for _, c := range []struct {
		name, file, content string
		dirty, units        string
		result              lang.Result
		runs                []string
	}{
		{"no affected test", "zero.toy", "zero() {\n\techo 1\n}\n", toyNone, toyRed, lang.Green, []string{"dirty"}},
		{"affected tests", "calc.toy", toySwap, toyGreen, toyRed, lang.Red, []string{"dirty", "units"}},
		{"affected tests gone", "calc.toy", toySwap, toyGreen, toyNone, lang.Green, []string{"dirty", "units", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			l := toyCanned{dirty: c.dirty, all: toyGreen, units: c.units, cov: toyCovMap, log: log}
			if s, problem := Before(l, config(), root); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}

			s, problem := State(l, config(), root, map[string]string{c.file: c.content}, false)

			if got := runs(t, log); problem != "" || s.Result != c.result || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q, runs %v; want %v, runs %v", s.Result, problem, got, c.result, c.runs)
			}
		})
	}
}

// Before an edit, a clean tree is green once its coverage map has no failed
// unit, without a test run, and that map becomes HEAD's, with the package
// list (#193, #194, Q66). A failed unit, or a dirty tree, runs the tests.
func TestBefore(t *testing.T) {
	failed := "fail test_add\n"
	for _, c := range []struct {
		name            string
		dirty, depsFail bool
		cov             string
		result          lang.Result
		runs            []string
		head            string // the map of HEAD: none, with or without its package list
	}{
		{"clean, map green", false, false, toyCovMap, lang.Green, []string{"map", "deps"}, "with deps"},
		{"clean, package list fails", false, true, toyCovMap, lang.Green, []string{"map", "deps"}, "without deps"},
		{"clean, a unit failed", false, false, failed, lang.Red, []string{"map", "deps", "dirty"}, "with deps"},
		{"clean, no map", false, false, toyNoMap, lang.Red, []string{"map", "dirty"}, "none"},
		{"dirty", true, false, toyCovMap, lang.Red, []string{"dirty"}, "none"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if c.dirty {
				fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toySwap)
			}
			l := toyCanned{dirty: toyRed, all: toyGreen, cov: c.cov, depsFail: c.depsFail, log: log}

			s, problem := Before(l, config(), root)

			if got := runs(t, log); problem != "" || s.Result != c.result || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q, runs %v; want %v, runs %v", s.Result, problem, got, c.result, c.runs)
			}
			if got := headOf(root); got != c.head {
				t.Errorf("map of HEAD: %s, want %s", got, c.head)
			}
		})
	}
}

// A map that fails is not HEAD's, even with an older one cached.
func TestBeforeMapFailsOverOlderMap(t *testing.T) {
	root, log := toyProject(t)
	if _, problem := Before(toyCanned{dirty: toyRed, cov: toyCovMap, log: log}, config(), root); problem != "" {
		t.Fatal(problem)
	}
	heads, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_CACHE_HOME"), "todd", "*", "head-map.json"))
	if len(heads) != 1 {
		t.Fatalf("maps of HEAD: %v, want one", heads)
	}
	if err := os.Remove(heads[0]); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), toySwap) // test_add ran it: the map runs again
	commit := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "swap")
	commit.Dir = root
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}

	s, _ := Before(toyCanned{dirty: toyRed, cov: toyNoMap, log: log}, config(), root)

	if got := headOf(root); s.Result != lang.Red || got != "none" {
		t.Errorf("got %v, map of HEAD %s; want red, none", s.Result, got)
	}
}

// headOf says whether root has a map of HEAD, and whether with its package
// list.
func headOf(root string) string {
	head, ok := covcache.LoadHead(root)
	switch {
	case !ok:
		return "none"
	case head.Deps == nil:
		return "without deps"
	}
	return "with deps"
}

// A coverage map that times out says amber at once: the tests would only
// time out again.
func TestBeforeMapTimesOut(t *testing.T) {
	root, log := toyProject(t)
	c := config()
	c.Until = time.Now().Add(300 * time.Millisecond)
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	s, problem := Before(toySlow{toyCanned{log: log}}, c, root)

	if n := toolRuns(t, c.Metrics); problem != "" || s.Result != lang.Amber || s.Cause != "timeout" || n != 1 {
		t.Errorf("got %v %q %q, %d tool runs; want amber timeout, only the map's", s.Result, s.Cause, problem, n)
	}
}

// toolRuns counts the tool runs in the metrics file path, a killed one too.
func toolRuns(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec struct{ Msg string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "tool run" {
			n++
		}
	}
	return n
}

// slow is canned whose coverage map hangs.
type slow struct{ canned }

func (slow) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sleep", "5"}}
}

// toySlow is toyCanned whose coverage map hangs.
type toySlow struct{ toyCanned }

func (toySlow) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sleep", "5"}}
}

// Without a shadow copy no test runs: that is a problem.
func TestStateWithoutShadowCopy(t *testing.T) {
	root, log := toyProject(t)
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))

	if _, problem := State(toyCanned{log: log}, config(), root, nil, false); problem == "" || len(runs(t, log)) != 0 {
		t.Errorf("problem %q, runs %v; want a problem, no run", problem, runs(t, log))
	}
}

// The dirty tests are every test of the test files that differ from HEAD,
// on disk or in the edit's files.
func TestDirtyTests(t *testing.T) {
	root, _ := toyProject(t)
	fixture.WriteFile(t, filepath.Join(root, "extra_test.toy"), "test_extra() {\n\t:\n}\n")

	got := DirtyTests(toy.Toy{}, root, "HEAD", map[string]string{"calc_test.toy": toyMore})

	if slices.Sort(got); !slices.Equal(got, []string{"test_add", "test_extra", "test_more"}) {
		t.Errorf("got %v, want test_add, test_extra, test_more", got)
	}
}

// The affected tests come from the map of HEAD, not the latest map (ADR
// 0007, #194): against the latest map, of the edited tree, nothing changed,
// yet test_add, which ran add at HEAD, runs.
func TestStateAffectedReadsHeadMap(t *testing.T) {
	root, log := toyProject(t)
	l := toyCanned{dirty: toyGreen, all: toyGreen, units: toyRed, cov: toyCovMap, log: log}
	if s, problem := Before(l, config(), root); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	files := map[string]string{"calc.toy": toySwap}
	shadow, problem := runner.ShadowWith(root, files)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	edited, err := covcache.Scan(shadow, l)
	if err != nil {
		t.Fatal(err)
	}
	head, _ := covcache.LoadHead(root)
	if err := covcache.Save(root, covcache.Cache{Tree: edited, Map: head.Map}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	s, problem := State(l, config(), root, files, false)

	if got := runs(t, log); problem != "" || s.Result != lang.Red || !slices.Equal(got, []string{"dirty", "units"}) {
		t.Errorf("got %v %q, runs %v; want red, runs [dirty units]", s.Result, problem, got)
	}
}
