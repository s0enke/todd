package golang

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Each test and data set with a pass or fail event has a result (#229),
// keyed by package and name like the coverage map's units. A test the run
// never finished (cut short by the timeout) and the tests of a package whose
// build failed have none.
func TestUnitResults(t *testing.T) {
	stdout := `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"run","Package":"example.com/calc","Test":"TestSub"}
{"Action":"run","Package":"example.com/calc","Test":"TestSub/neg"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSub/neg"}
{"Action":"run","Package":"example.com/calc","Test":"TestSub/pos"}
{"Action":"pass","Package":"example.com/calc","Test":"TestSub/pos"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSub"}
{"Action":"fail","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc/slow","Test":"TestSlow"}
{"Action":"output","Package":"example.com/calc/slow","Test":"TestSlow","Output":"panic: test timed out after 1s\n"}
{"Action":"fail","Package":"example.com/calc/slow"}
{"ImportPath":"example.com/calc/broken [example.com/calc/broken.test]","Action":"build-output","Output":"x.go:3:2: undefined: y\n"}
{"Action":"start","Package":"example.com/calc/broken"}
{"Action":"fail","Package":"example.com/calc/broken","FailedBuild":"example.com/calc/broken [example.com/calc/broken.test]"}
`
	got := unitResults([]byte(stdout))

	want := map[[2]string]bool{
		{"example.com/calc", "TestAdd"}:     true,
		{"example.com/calc", "TestSub"}:     false,
		{"example.com/calc", "TestSub/neg"}: false,
		{"example.com/calc", "TestSub/pos"}: true,
		{"example.com/calc/broken", ""}:     false, // its tests do not build (#221)
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for u, passed := range want {
		if r, ok := got[u]; !ok || r != passed {
			t.Errorf("%v: got %v (has result: %v), want %v", u, r, ok, passed)
		}
	}
}

// Each package with a final pass or fail event has its time and result
// (#515); test events do not count, so a package whose stream stops first
// has none. A package cut short by -timeout ends with fail like any other:
// go test -json has no timeout field (Q83).
func TestPackageTimes(t *testing.T) {
	stdout := `{"Action":"start","Package":"example.com/calc/cut"}
{"Action":"run","Package":"example.com/calc/cut","Test":"TestCut"}
{"Action":"pass","Package":"example.com/calc/cut","Test":"TestCut","Elapsed":0.3}
{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd","Elapsed":0.4}
{"Action":"pass","Package":"example.com/calc","Elapsed":1.5}
{"Action":"run","Package":"example.com/calc/slow","Test":"TestSlow"}
{"Action":"output","Package":"example.com/calc/slow","Test":"TestSlow","Output":"panic: test timed out after 2s\n"}
{"Action":"fail","Package":"example.com/calc/slow","Elapsed":2.01}
`
	got := packageTimes([]byte(stdout))

	want := map[string]lang.PackageTime{
		"example.com/calc":      {Elapsed: 1500 * time.Millisecond, Passed: true},
		"example.com/calc/slow": {Elapsed: 2010 * time.Millisecond},
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A package's tests build with its deps and their test imports' deps; only
// the module's own packages (Match) count (#194).
func TestParseDeps(t *testing.T) {
	stdout := `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "example.com/calc", "Match": ["./..."], "Deps": ["strings"], "TestImports": ["testing"]}
{"ImportPath": "example.com/calc/num", "Match": ["./..."], "Deps": ["example.com/calc", "strings"]}
{"ImportPath": "example.com/calc/other", "Match": ["./..."], "XTestImports": ["example.com/calc/num", "testing"]}
`
	got, err := Go{}.ParseDeps([]byte(stdout))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"example.com/calc":       {"example.com/calc", "strings", "testing"},
		"example.com/calc/num":   {"example.com/calc", "example.com/calc/num", "strings"},
		"example.com/calc/other": {"example.com/calc", "example.com/calc/num", "example.com/calc/other", "strings", "testing"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for p, deps := range want {
		if g := slices.Sorted(slices.Values(got[p])); !slices.Equal(slices.Compact(g), deps) {
			t.Errorf("%s: got %v, want %v", p, g, deps)
		}
	}
}

// With -test, a package's test binary (p.test) lists everything it links,
// also what testing needs (Q66); test variants (p [q.test]) fold back to p
// by ForTest and are no package of their own.
func TestParseDepsTestBinaries(t *testing.T) {
	stdout := `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "testing", "Standard": true, "Deps": ["strings"]}
{"ImportPath": "example.com/calc", "Match": ["./..."]}
{"ImportPath": "example.com/calc [example.com/calc.test]", "Match": ["./..."], "ForTest": "example.com/calc", "Deps": ["testing"]}
{"ImportPath": "example.com/calc.test", "Name": "main", "Deps": ["example.com/calc [example.com/calc.test]", "strings", "testing"]}
`
	got, err := Go{}.ParseDeps([]byte(stdout))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com/calc", "strings", "testing"}
	if len(got) != 1 {
		t.Fatalf("got %v, want only example.com/calc", got)
	}
	if g := slices.Compact(slices.Sorted(slices.Values(got["example.com/calc"]))); !slices.Equal(g, want) {
		t.Errorf("got %v, want %v", g, want)
	}
}

// Go matches -run level by level, so one pattern for units of different
// depths runs more than they are (#183): top-level units share one go test,
// each test with data sets gets its own, at its own depth. A pattern runs
// only in the packages whose units need it (#269).
func TestUnitsCommandRun(t *testing.T) {
	p := func(tests ...string) []lang.Unit {
		var units []lang.Unit
		for _, name := range tests {
			units = append(units, lang.Unit{Package: "p", Test: name})
		}
		return units
	}
	q := func(test string) lang.Unit { return lang.Unit{Package: "q", Test: test} }
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  []string // pattern, its packages, ...
	}{
		{"top-level", p("TestB", "TestA"), []string{"^(TestA|TestB)$", "p"}},
		{"data sets", p("TestCorpus/go/b", "TestCorpus/go/a"), []string{"^(TestCorpus)$/^(go)$/^(a|b)$", "p"}},
		{"top-level and data sets", p("TestA", "TestCorpus/go/a"), []string{"^(TestA)$", "p", "^(TestCorpus)$/^(go)$/^(a)$", "p"}},
		{"data sets of two tests", p("TestX/a", "TestCorpus/go/a"), []string{"^(TestCorpus)$/^(go)$/^(a)$", "p", "^(TestX)$/^(a)$", "p"}},
		{"data sets of two depths in one test", p("TestP/a", "TestP/b/c"), []string{"^(TestP)$/^(a|b)$", "p"}},
		{"quoted", p("TestX/a.b"), []string{`^(TestX)$/^(a\.b)$`, "p"}},
		{"whole package", p("", "TestA"), []string{"", "p", "^(TestA)$", "p"}}, // Test "": every test (#194)
		{"whole package twice", p("", ""), []string{"", "p"}},
		{"whole package and a test elsewhere", append(p(""), q("TestA")), []string{"", "p", "^(TestA)$", "q"}},
		{"top-level of two packages", append(p("TestB"), q("TestA"), q("TestC")), []string{"^(TestA|TestB|TestC)$", "p q"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			argv := Go{}.UnitsCommand("1m", c.units)
			// sh -c <script> sh <pattern> <packages>...: one go test per pattern.
			if len(argv) < 4 || argv[0] != "sh" || argv[1] != "-c" || argv[3] != "sh" || !slices.Equal(argv[4:], c.want) {
				t.Errorf("argv %q, want sh -c <script> sh %q", argv, c.want)
			}
		})
	}
}

// TestUnitsCommandRun for UnitsCommandD (Q84's expand step): each call
// also carries its limit.
func TestUnitsCommandDRun(t *testing.T) {
	p := func(tests ...string) []lang.Unit {
		var units []lang.Unit
		for _, name := range tests {
			units = append(units, lang.Unit{Package: "p", Test: name})
		}
		return units
	}
	q := func(test string) lang.Unit { return lang.Unit{Package: "q", Test: test} }
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  []string // pattern, its packages, its limit, ...
	}{
		{"top-level", p("TestB", "TestA"), []string{"^(TestA|TestB)$", "p", "1m0s"}},
		{"data sets", p("TestCorpus/go/b", "TestCorpus/go/a"), []string{"^(TestCorpus)$/^(go)$/^(a|b)$", "p", "1m0s"}},
		{"top-level and data sets", p("TestA", "TestCorpus/go/a"), []string{"^(TestA)$", "p", "1m0s", "^(TestCorpus)$/^(go)$/^(a)$", "p", "1m0s"}},
		{"data sets of two tests", p("TestX/a", "TestCorpus/go/a"), []string{"^(TestCorpus)$/^(go)$/^(a)$", "p", "1m0s", "^(TestX)$/^(a)$", "p", "1m0s"}},
		{"data sets of two depths in one test", p("TestP/a", "TestP/b/c"), []string{"^(TestP)$/^(a|b)$", "p", "1m0s"}},
		{"quoted", p("TestX/a.b"), []string{`^(TestX)$/^(a\.b)$`, "p", "1m0s"}},
		{"whole package", p("", "TestA"), []string{"", "p", "1m0s", "^(TestA)$", "p", "1m0s"}}, // Test "": every test (#194)
		{"whole package twice", p("", ""), []string{"", "p", "1m0s"}},
		{"whole package and a test elsewhere", append(p(""), q("TestA")), []string{"", "p", "1m0s", "^(TestA)$", "q", "1m0s"}},
		{"top-level of two packages", append(p("TestB"), q("TestA"), q("TestC")), []string{"^(TestA|TestB|TestC)$", "p q", "1m0s"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			argv := Go{}.UnitsCommandD(minute, c.units)
			// sh -c <script> sh <pattern> <packages> <limit>...: one go test per pattern.
			if len(argv) < 4 || argv[0] != "sh" || argv[1] != "-c" || argv[3] != "sh" || !slices.Equal(argv[4:], c.want) {
				t.Errorf("argv %q, want sh -c <script> sh %q", argv, c.want)
			}
		})
	}
}

// TestUnitsCommandDeeperDataSetFirst for UnitsCommandD.
func TestUnitsCommandDDeeperDataSetFirst(t *testing.T) {
	argv := Go{}.UnitsCommandD(minute, []lang.Unit{{Package: "p", Test: "TestP/b/c"}, {Package: "p", Test: "TestP/a"}})
	if want := []string{"^(TestP)$/^(a|b)$", "p", "1m0s"}; len(argv) < 4 || !slices.Equal(argv[4:], want) {
		t.Errorf("argv %q, want sh -c <script> sh %q", argv, want)
	}
}

// TestUnitsCommandStable for UnitsCommandD.
func TestUnitsCommandDStable(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestA"}, {Package: "p", Test: "TestB/x"}, {Package: "q", Test: "TestC/y"}, {Package: "r", Test: ""}}
	first := Go{}.UnitsCommandD(minute, units)
	for range 20 {
		if again := (Go{}).UnitsCommandD(minute, units); !slices.Equal(again, first) {
			t.Fatalf("argv %q, then %q: want the same", first, again)
		}
	}
	if runs := []string{first[4], first[7], first[10], first[13]}; !slices.IsSorted(runs) {
		t.Errorf("runs %q, want sorted", runs)
	}
}

// Parse reads the run's verdict from `go test -json` events: a failed test
// or package (TestMain exits 1) is red; a timeout, a panic, a failed build and a run without tests are
// amber, each with its cause. Test output is no verdict of its own.
func TestParseGoTestJSON(t *testing.T) {
	for _, c := range []struct {
		name, stdout string
		result       lang.Result
		cause        string
	}{
		{"green", `{"Action":"start","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"=== RUN   TestAdd\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"--- PASS: TestAdd (0.00s)\n"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Output":"PASS\n"}
{"Action":"pass","Package":"example.com/calc"}
`, lang.Green, ""},
		{"red", `{"Action":"start","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"=== RUN   TestAdd\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"--- FAIL: TestAdd (0.00s)\n"}
{"Action":"fail","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Output":"FAIL\n"}
{"Action":"fail","Package":"example.com/calc"}
`, lang.Red, ""},
		{"timeout", `{"Action":"start","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc","Test":"TestSlow"}
{"Action":"output","Package":"example.com/calc","Test":"TestSlow","Output":"=== RUN   TestSlow\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestSlow","Output":"panic: test timed out after 1s\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestSlow","Output":"\trunning tests:\n"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSlow"}
{"Action":"fail","Package":"example.com/calc"}
`, lang.Amber, "timeout"},
		{"panic", `{"Action":"start","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc","Test":"TestBoom"}
{"Action":"output","Package":"example.com/calc","Test":"TestBoom","Output":"=== RUN   TestBoom\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestBoom","Output":"--- FAIL: TestBoom (0.00s)\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestBoom","Output":"panic: boom [recovered]\n"}
{"Action":"fail","Package":"example.com/calc","Test":"TestBoom"}
{"Action":"fail","Package":"example.com/calc"}
`, lang.Amber, "panic"},
		{"compile error", `{"ImportPath":"example.com/calc [example.com/calc.test]","Action":"build-output","Output":"./calc_test.go:3:2: undefined: y\n"}
{"ImportPath":"example.com/calc [example.com/calc.test]","Action":"build-fail"}
{"Action":"start","Package":"example.com/calc"}
{"Action":"output","Package":"example.com/calc","Output":"FAIL\texample.com/calc [build failed]\n"}
{"Action":"fail","Package":"example.com/calc","FailedBuild":"example.com/calc [example.com/calc.test]"}
`, lang.Amber, "compile-error"},
		{"zero tests", `{"Action":"start","Package":"example.com/calc"}
{"Action":"output","Package":"example.com/calc","Output":"testing: warning: no tests to run\n"}
{"Action":"output","Package":"example.com/calc","Output":"PASS\n"}
{"Action":"pass","Package":"example.com/calc"}
`, lang.Amber, "zero-tests"},
		{"package fails, no test fails", `{"Action":"start","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"=== RUN   TestAdd\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"--- PASS: TestAdd (0.00s)\n"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Output":"PASS\n"}
{"Action":"output","Package":"example.com/calc","Output":"FAIL\texample.com/calc\t0.01s\n"}
{"Action":"fail","Package":"example.com/calc"}
`, lang.Red, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if r, cause := (Go{}).Parse([]byte(c.stdout)); r != c.result || cause != c.cause {
				t.Errorf("got %v/%q, want %v/%q", r, cause, c.result, c.cause)
			}
		})
	}
}

// Build output that reads like a panic is no test's panic: only test output
// says timeout or panic (#442).
func TestParseBuildOutputIsNoPanic(t *testing.T) {
	stdout := `{"ImportPath":"example.com/calc [example.com/calc.test]","Action":"build-output","Output":"panic: test timed out\n"}
{"ImportPath":"example.com/calc [example.com/calc.test]","Action":"build-fail"}
{"Action":"start","Package":"example.com/calc"}
{"Action":"fail","Package":"example.com/calc","FailedBuild":"example.com/calc [example.com/calc.test]"}
`
	if r, cause := (Go{}).Parse([]byte(stdout)); r != lang.Amber || cause != "compile-error" {
		t.Errorf("got %v/%q, want amber/compile-error", r, cause)
	}
}

// A _test.go file is a test, any other .go file production code; the rest
// (docs, the manifest) is not gated.
func TestClassifyGoFiles(t *testing.T) {
	for path, want := range map[string]lang.Kind{
		"calc/calc.go":      lang.Production,
		"calc/calc_test.go": lang.Test,
		"go.mod":            lang.Other,
		"README.md":         lang.Other,
	} {
		if got := (Go{}).Classify(path); got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}

// With only, Units hands the helper those units' packages and names in
// .todd-units/only.json; without, there is no list and the helper runs
// every test.
func TestUnitsOnlyList(t *testing.T) {
	if _, ok := (Go{}).UnitsD(time.Minute, nil).Files[".todd-units/only.json"]; ok {
		t.Error("only.json without only")
	}
	got := string(Go{}.UnitsD(time.Minute, []lang.Unit{{Package: "p", Test: "TestA"}, {Package: "q", Test: "TestB/x"}}).Files[".todd-units/only.json"])
	if want := `[{"Package":"p","Test":"TestA"},{"Package":"q","Test":"TestB/x"}]`; got != want {
		t.Errorf("only.json %s, want %s", got, want)
	}
}

// The order of units does not matter: a test's pattern is cut at its
// shallowest data set also when a deeper one comes first (#183).
func TestUnitsCommandDeeperDataSetFirst(t *testing.T) {
	argv := Go{}.UnitsCommand("1m", []lang.Unit{{Package: "p", Test: "TestP/b/c"}, {Package: "p", Test: "TestP/a"}})
	if want := []string{"^(TestP)$/^(a|b)$", "p"}; len(argv) < 4 || !slices.Equal(argv[4:], want) {
		t.Errorf("argv %q, want sh -c <script> sh %q", argv, want)
	}
}

// The same units give the same command, its runs sorted: the command is part
// of a stored run's key (#347, Q74).
func TestUnitsCommandStable(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestA"}, {Package: "p", Test: "TestB/x"}, {Package: "q", Test: "TestC/y"}, {Package: "r", Test: ""}}
	first := Go{}.UnitsCommand("1m", units)
	for range 20 {
		if again := (Go{}).UnitsCommand("1m", units); !slices.Equal(again, first) {
			t.Fatalf("argv %q, then %q: want the same", first, again)
		}
	}
	if runs := []string{first[4], first[6], first[8], first[10]}; !slices.IsSorted(runs) {
		t.Errorf("runs %q, want sorted", runs)
	}
}

// minute is a limit of 1 m for every go test call.
func minute([]lang.Unit) time.Duration { return time.Minute }

// The commands that run every test, the named tests or the coverage map's
// units stop at the limit they are given (Q84).
func TestCommandsTakeTheLimit(t *testing.T) {
	for name, c := range map[string]struct {
		argv  []string
		after string // the argument the limit follows
	}{
		"every test":   {Go{}.TestCommandD(90 * time.Second), "-timeout"},
		"named tests":  {Go{}.NamedTestsCommandD(90*time.Second, []string{"TestA"}), "-timeout"},
		"coverage map": {Go{}.UnitsD(90*time.Second, nil).Argv, "./.todd-units/main.go"}, // the helper's test timeout
	} {
		if i := slices.Index(c.argv, c.after); i < 0 || i+1 >= len(c.argv) || c.argv[i+1] != "1m30s" {
			t.Errorf("%s: argv %q, want 1m30s after %q", name, c.argv, c.after)
		}
	}
}

// A units command asks its limit once per go test call, with exactly that
// call's units, and the call stops at that answer (Q84): todd owns the
// rule, the adapter the split into calls.
func TestUnitsCommandAsksLimitPerCall(t *testing.T) {
	units := []lang.Unit{{Package: "p", Test: "TestA"}, {Package: "r", Test: ""}, {Package: "q", Test: "TestB/x"}, {Package: "q", Test: "TestC"}, {Package: "q", Test: "TestB/y"}}
	for range 20 { // the calls in the same order every time (#347)
		var asked [][]lang.Unit
		limit := func(call []lang.Unit) time.Duration {
			asked = append(asked, call)
			return time.Duration(len(asked)) * time.Minute
		}

		argv := Go{}.UnitsCommandD(limit, units)

		// sh -c <script> sh <pattern> <packages> <limit>...: one go test per pattern.
		if want := []string{"", "r", "1m0s", "^(TestA|TestC)$", "p q", "2m0s", "^(TestB)$/^(x|y)$", "q", "3m0s"}; len(argv) < 4 || !slices.Equal(argv[4:], want) {
			t.Fatalf("argv %q, want sh -c <script> sh %q", argv, want)
		}
		if want := [][]lang.Unit{{units[1]}, {units[0], units[3]}, {units[2], units[4]}}; !reflect.DeepEqual(asked, want) {
			t.Fatalf("asked for %v, want once per call with its units: %v", asked, want)
		}
	}
}

// go list output that does not read is an error.
func TestParseDepsBrokenOutput(t *testing.T) {
	if _, err := (Go{}).ParseDeps([]byte(`{"ImportPath": "example.com/calc"`)); err == nil {
		t.Error("truncated go list output: want an error")
	}
}

// UnitsCommand runs the units under the timeout it is given (#396): a test
// that hangs ends at it, and Parse reads the run as a timeout.
func TestUnitsCommandStopsAtTimeout(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":       "module example.com/p\n\ngo 1.24\n",
		"hang_test.go": "package p\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestHang(t *testing.T) { time.Sleep(time.Hour) }\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv := Go{}.UnitsCommandD(func([]lang.Unit) time.Duration { return 2 * time.Second }, []lang.Unit{{Package: "example.com/p", Test: "TestHang"}})
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root

	stdout, _ := cmd.Output() // exits non-zero: the test timed out

	if r, cause := (Go{}).Parse(stdout); r != lang.Amber || cause != "timeout" {
		t.Errorf("got %v %q, want amber \"timeout\"", r, cause)
	}
}

// FirstFailureCommand runs the units like UnitsCommand but stops at the
// first failing test (Q80): no later test of its package starts, and no
// later go test runs.
func TestFirstFailureCommandStops(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"m_test.go":   "package m\n\nimport \"testing\"\n\nfunc TestFail(t *testing.T) { t.Fatal(\"fails\") }\n\nfunc TestLater(t *testing.T) {}\n",
		"q/q_test.go": "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) { t.Run(\"x\", func(t *testing.T) {}) }\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv := Go{}.FirstFailureCommandD(func([]lang.Unit) time.Duration { return time.Minute }, []lang.Unit{
		{Package: "example.com/m", Test: "TestFail"},
		{Package: "example.com/m", Test: "TestLater"},
		{Package: "example.com/m/q", Test: "TestQ/x"}, // its own go test, after the first
	})
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root

	stdout, _ := cmd.Output() // exits non-zero: a test failed

	got := unitResults(stdout)
	if len(got) != 1 || got[[2]string{"example.com/m", "TestFail"}] {
		t.Errorf("got %v, want only TestFail failed", got)
	}
}
