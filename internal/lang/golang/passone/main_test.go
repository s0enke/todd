package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// selection turns the plan's tests into a -test.run regex; no tests is every
// test, whether the plan omitted the field (nil) or gave an empty list.
func TestSelection(t *testing.T) {
	if got := selection(nil); got != "" {
		t.Errorf("nil tests: got %q, want \"\" (all)", got)
	}
	if got := selection([]string{}); got != "" {
		t.Errorf("empty tests: got %q, want \"\" (all)", got)
	}
	if got := selection([]string{"TestA", "TestB"}); got != "^(TestA|TestB)$" {
		t.Errorf("got %q", got)
	}
}

// selection takes a data set as todd's units run does (#1148): split at "/",
// each level its own quoted alternation down to the shallowest name, so
// TestFoo/case_1 runs that subtest instead of matching no top-level test.
func TestSelectionDataSets(t *testing.T) {
	for _, tc := range []struct {
		tests []string
		want  string
	}{
		{[]string{"TestFoo/case_1"}, "^(TestFoo)$/^(case_1)$"},
		{[]string{"TestFoo/a.b", "TestBar/c"}, `^(TestBar|TestFoo)$/^(a\.b|c)$`},
		{[]string{"TestFoo/x", "TestBar"}, "^(TestBar|TestFoo)$"},
	} {
		if got := selection(tc.tests); got != tc.want {
			t.Errorf("selection(%q) = %q; want %q", tc.tests, got, tc.want)
		}
	}
}

// verdict reads a run's outcome from its ProcessState into mutago's
// categories: a test binary that exited 0 escaped, one that exited non-zero
// killed, one that todd's limit timed out is timedout (the helper reruns it
// alone, #1092), and one that did not exit for another reason errored,
// whether a signal ended it or it never started.
func TestVerdict(t *testing.T) {
	for _, c := range []struct {
		name string
		o    outcome
		want string
	}{
		{"passed", outcome{exited: true, code: 0}, "escaped"},
		{"failed", outcome{exited: true, code: 1}, "killed"},
		{"other non-zero", outcome{exited: true, code: 5}, "killed"},
		{"signaled", outcome{signaled: true, code: -1}, "errored"},
		{"timed out", outcome{timedOut: true}, "timedout"},
		{"never started", outcome{}, "errored"},
	} {
		if got := verdict(c.o); got != c.want {
			t.Errorf("%s: verdict(%+v) = %q, want %q", c.name, c.o, got, c.want)
		}
	}
}

// raw builds an entry from its JSON, as a mutago listing entry is read; the
// helper carries it into the report verbatim, so a test's want is its bytes.
func raw(s string) entry {
	var e entry
	if err := json.Unmarshal([]byte(s), &e); err != nil {
		panic(err)
	}
	return e
}

// assemble puts each mutant in mutago's report by its verdict, with its
// listing entry (its diff included, so an errored mutant is read, not
// fail-closed); a skipped mutant (one that does not compile) is left out.
func TestAssemble(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}, {N: 4, ID: "d"}}
	byID := map[string]entry{
		"a": raw(`{"ID":"a","Diff":"da"}`), "b": raw(`{"ID":"b","Diff":"db"}`),
		"c": raw(`{"ID":"c","Diff":"dc"}`), "d": raw(`{"ID":"d","Diff":"dd"}`),
	}

	got := assemble(plan, byID, []string{"killed", "escaped", "errored", "skipped"})

	want := report{
		Killed:  []entry{raw(`{"ID":"a","Diff":"da"}`)},
		Escaped: []entry{raw(`{"ID":"b","Diff":"db"}`)},
		Errored: []entry{raw(`{"ID":"c","Diff":"dc"}`)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The report uses mutago's lowercase keys, so todd's Resolve, which rewrites
// them in place on a raw map (doc["killed"]), updates them rather than leaving
// stale capitalized lists behind.
func TestReportKeys(t *testing.T) {
	b, err := json.Marshal(report{Killed: []entry{raw(`{"ID":"a"}`)}})
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		t.Fatal(err)
	}
	if _, ok := keys["killed"]; !ok {
		t.Errorf("want lowercase key \"killed\", got keys %v", keys)
	}
	if _, ok := keys["Killed"]; ok {
		t.Errorf("want no capitalized key \"Killed\", got keys %v", keys)
	}
}

// run gates on a baseline run of the unmutated package, then runs each
// mutant against its tests and assembles the report.
func TestRun(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`), raw(`{"ID":"b","Diff":"db"}`), raw(`{"ID":"c","Diff":"dc"}`)}
	verdicts := map[string]string{"a": "killed", "b": "escaped", "c": "errored"}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant:   func(m mutant, _ entry, _ string) string { return verdicts[m.ID] },
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{
		Killed:  []entry{raw(`{"ID":"a","Diff":"da"}`)},
		Escaped: []entry{raw(`{"ID":"b","Diff":"db"}`)},
		Errored: []entry{raw(`{"ID":"c","Diff":"dc"}`)},
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
}

// On the one-build path (#1118), a clean one build runs each switched mutant
// against that binary with its own tests and limit, not its own build: run
// consults oneBuild, dispatches each switched mutant to switched with its full
// plan entry, and assembles the report from those verdicts.
func TestRunOneBuild(t *testing.T) {
	plan := []mutant{
		{N: 1, ID: "a", Tests: []string{"TestA"}, LimitMs: 1000},
		{N: 2, ID: "b", Tests: []string{"TestB"}, LimitMs: 2000},
		{N: 3, ID: "c", LimitMs: 3000},
	}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`), raw(`{"ID":"b","Diff":"db"}`), raw(`{"ID":"c","Diff":"dc"}`)}
	verdicts := map[string]string{"a": "killed", "b": "escaped", "c": "errored"}
	var mu sync.Mutex
	ran := map[int]mutant{}
	built := false
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuild: func(p []mutant, _ string) (map[int]bool, bool) {
			mu.Lock()
			defer mu.Unlock()
			built = true
			sw := map[int]bool{}
			for _, m := range p {
				sw[m.N] = true
			}
			return sw, false
		},
		switched: func(m mutant, _ string) string {
			mu.Lock()
			ran[m.N] = m
			mu.Unlock()
			return verdicts[m.ID]
		},
		mutant: func(mutant, entry, string) string {
			t.Error("a switched mutant built on its own; want it run against the one build")
			return ""
		},
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{
		Killed:  []entry{raw(`{"ID":"a","Diff":"da"}`)},
		Escaped: []entry{raw(`{"ID":"b","Diff":"db"}`)},
		Errored: []entry{raw(`{"ID":"c","Diff":"dc"}`)},
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
	if !built {
		t.Error("oneBuild was not called; want the package built once")
	}
	for _, m := range plan {
		got, ok := ran[m.N]
		if !ok {
			t.Errorf("mutant %d did not run against the one build", m.N)
			continue
		}
		if !reflect.DeepEqual(got.Tests, m.Tests) || got.LimitMs != m.LimitMs {
			t.Errorf("mutant %d ran with tests %v limit %d; want tests %v limit %d", m.N, got.Tests, got.LimitMs, m.Tests, m.LimitMs)
		}
	}
}

// A failed one build (#1118) falls back to a per-mutant build for every
// mutant, with the same verdicts: oneBuild reports the build failed, so run
// runs each mutant through its own build (mutant), never against the one
// binary, even though every mutant was switchable.
func TestRunOneBuildFailsBack(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`), raw(`{"ID":"b","Diff":"db"}`)}
	verdicts := map[string]string{"a": "killed", "b": "escaped"}
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuild: func(p []mutant, _ string) (map[int]bool, bool) {
			sw := map[int]bool{}
			for _, m := range p {
				sw[m.N] = true
			}
			return sw, true // every mutant switched, but the build failed
		},
		switched: func(m mutant, _ string) string {
			t.Errorf("mutant %d ran against a failed one build; want its own build", m.N)
			return ""
		},
		mutant: func(m mutant, _ entry, _ string) string { return verdicts[m.ID] },
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{Killed: []entry{raw(`{"ID":"a","Diff":"da"}`)}, Escaped: []entry{raw(`{"ID":"b","Diff":"db"}`)}, WholeFallback: true}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
}

// An unswitchable mutant (#1118) the one build did not fold in runs through its
// own build, while the switched mutants run against the one binary: run
// dispatches each mutant by whether oneBuild switched it.
func TestRunOneBuildUnswitchable(t *testing.T) {
	plan := []mutant{{N: 1, ID: "sw"}, {N: 2, ID: "own"}}
	listing := []entry{raw(`{"ID":"sw","Diff":"ds"}`), raw(`{"ID":"own","Diff":"do"}`)}
	var mu sync.Mutex
	viaSwitched, viaOwn := map[int]bool{}, map[int]bool{}
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuild: func([]mutant, string) (map[int]bool, bool) {
			return map[int]bool{1: true}, false // only mutant 1 switched
		},
		switched: func(m mutant, _ string) string {
			mu.Lock()
			viaSwitched[m.N] = true
			mu.Unlock()
			return "killed"
		},
		mutant: func(m mutant, _ entry, _ string) string {
			mu.Lock()
			viaOwn[m.N] = true
			mu.Unlock()
			return "escaped"
		},
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{Killed: []entry{raw(`{"ID":"sw","Diff":"ds"}`)}, Escaped: []entry{raw(`{"ID":"own","Diff":"do"}`)}, OwnBuilds: 1}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
	if !viaSwitched[1] || viaOwn[1] {
		t.Errorf("mutant 1 (switched) ran via switched=%v own=%v; want switched only", viaSwitched[1], viaOwn[1])
	}
	if viaSwitched[2] || !viaOwn[2] {
		t.Errorf("mutant 2 (unswitchable) ran via switched=%v own=%v; want own only", viaSwitched[2], viaOwn[2])
	}
}

// A mutant the type check took out of the switch (#1119) is left out of the
// report — neither killed nor survivor — as a mutant that fails to build is on
// the old path: run counts it in TypeCheckRemoved, and does not hand it to
// oneBuild or build it on its own. The remaining mutants run against the one
// build as before.
func TestRunTypeCheckRemoved(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`), raw(`{"ID":"b","Diff":"db"}`)}
	rr := runner{
		baseline:  func(string) string { return "" },
		typeCheck: func([]mutant, string) (map[int]bool, string) { return map[int]bool{1: true}, "" },
		oneBuild: func(p []mutant, _ string) (map[int]bool, bool) {
			for _, m := range p {
				if m.N == 1 {
					t.Error("oneBuild got the removed mutant 1; want it filtered out")
				}
			}
			return map[int]bool{2: true}, false
		},
		switched: func(m mutant, _ string) string { return "escaped" },
		mutant: func(m mutant, _ entry, _ string) string {
			t.Errorf("mutant %d built on its own; want it detected or switched", m.N)
			return ""
		},
	}

	rep, problem := run(plan, listing, "calc", 2, rr)
	rep.TypeCheckMs = 0 // timing is not deterministic; TestRunTypeCheckMs pins it

	want := report{
		Escaped:                 []entry{raw(`{"ID":"b","Diff":"db"}`)},
		TypeCheckRemoved:        1,
		TypeCheckRemovedMutants: []entry{raw(`{"ID":"a","Diff":"da"}`)},
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
}

// run times the type check and reports its wall time (#1119): a type check
// that takes real time reports a positive typeCheckMs, which todd adds to the
// pass 1 stats line.
func TestRunTypeCheckMs(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`)}
	rr := runner{
		baseline:         func(string) string { return "" },
		typeCheckRemoved: func([]mutant, string) map[int]bool { time.Sleep(2 * time.Millisecond); return nil },
		mutant:           func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run(plan, listing, "calc", 1, rr)

	if problem != "" || rep.TypeCheckMs <= 0 {
		t.Errorf("typeCheckMs = %d (%q); want a positive wall time", rep.TypeCheckMs, problem)
	}
}

// run carries the type check's problem to the report (#1119): when the check
// could not run it returns a non-empty problem, which run puts on the report so
// todd logs it on the pass 1 stats line. The problem is a stat, so run returns
// no problem of its own and the report still assembles.
func TestRunTypeCheckProblem(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}}
	listing := []entry{raw(`{"ID":"a","Diff":"da"}`)}
	rr := runner{
		baseline:  func(string) string { return "" },
		typeCheck: func([]mutant, string) (map[int]bool, string) { return nil, "todd: cannot type-check calc: boom" },
		mutant:    func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run(plan, listing, "calc", 1, rr)

	if problem != "" {
		t.Errorf("run returned problem %q; want none, a type-check problem is a stat", problem)
	}
	if rep.TypeCheckProblem != "todd: cannot type-check calc: boom" {
		t.Errorf("TypeCheckProblem = %q; want the check's problem on the report", rep.TypeCheckProblem)
	}
}

// A mutant that times out in the queue is rerun alone after the queue drains
// (#1092): a second timeout is a detection (killed), a pass on the rerun a
// survival (escaped). A mutant that did not time out is not rerun.
func TestRunRerunsTimeouts(t *testing.T) {
	// fast comes first, before the timed-out mutants, so a rerun loop that
	// breaks on the first non-timeout instead of skipping it leaves slow and
	// loop unresolved and is caught.
	plan := []mutant{{N: 1, ID: "fast"}, {N: 2, ID: "slow"}, {N: 3, ID: "loop"}}
	listing := []entry{raw(`{"ID":"fast"}`), raw(`{"ID":"slow"}`), raw(`{"ID":"loop"}`)}
	var mu sync.Mutex
	calls := map[string]int{}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant: func(m mutant, _ entry, _ string) string {
			mu.Lock()
			calls[m.ID]++
			n := calls[m.ID]
			mu.Unlock()
			switch {
			case m.ID == "slow" && n == 1: // slow under load, passes alone
				return "timedout"
			case m.ID == "slow":
				return "escaped"
			case m.ID == "loop": // hangs even alone
				return "timedout"
			default:
				return "escaped"
			}
		},
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{
		Killed:  []entry{raw(`{"ID":"loop"}`)},
		Escaped: []entry{raw(`{"ID":"fast"}`), raw(`{"ID":"slow"}`)},
		Reruns:  2, // slow and loop each rerun once
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
	}
	if calls["slow"] != 2 || calls["loop"] != 2 || calls["fast"] != 1 {
		t.Errorf("calls %v; want slow and loop rerun once each, fast not rerun", calls)
	}
}

// A checked run skips the baseline: todd's preamble already built the package,
// ran its unmutated tests and self-checked the wrapper (#1090), so runnerFor
// gives a baseline that returns no problem without running the tests. An
// unchecked run keeps the real baseline, which fails in an empty directory.
func TestRunnerForChecked(t *testing.T) {
	t.Chdir(t.TempDir()) // the real baseline's go test runs here, an empty dir
	if got := runnerFor("", config{Checked: true}).baseline("x"); got != "" {
		t.Errorf("checked: baseline ran (got %q); want it skipped", got)
	}
	if got := runnerFor("", config{Checked: false}).baseline("x"); got == "" {
		t.Error("unchecked: baseline skipped; want the real baseline, which fails here")
	}
}

// A red baseline is a problem, and no mutant runs.
func TestRunRedBaseline(t *testing.T) {
	rr := runner{
		baseline: func(string) string { return "todd: the tests of calc fail unmutated" },
		mutant:   func(mutant, entry, string) string { t.Fatal("ran a mutant despite a red baseline"); return "" },
	}
	if _, problem := run([]mutant{{N: 1, ID: "a"}}, nil, "calc", 1, rr); problem == "" {
		t.Error("a red baseline: want a problem")
	}
}

// parallel runs every item, at most `workers` at once. The fake work blocks
// on a gate until exactly `workers` are in, recording the peak: a wider pool
// shows a peak above `workers`, a narrower one never opens the gate (the
// test then hangs to its deadline).
func TestParallel(t *testing.T) {
	const n, workers = 5, 2
	var mu sync.Mutex
	running, most := 0, 0
	done := make([]bool, n)
	entered := make(chan struct{}, n)
	gate := make(chan struct{})
	go func() {
		for i := 0; i < workers; i++ {
			<-entered
		}
		close(gate)
	}()

	parallel(n, workers, func(i int) {
		mu.Lock()
		running++
		if running > most {
			most = running
		}
		mu.Unlock()
		entered <- struct{}{}
		<-gate
		mu.Lock()
		running--
		done[i] = true
		mu.Unlock()
	})

	for i, d := range done {
		if !d {
			t.Errorf("item %d was not run", i)
		}
	}
	if most != workers {
		t.Errorf("at most %d ran at once, want %d (workers)", most, workers)
	}
}

// runBin reads a run's outcome from its process: a clean exit with its code,
// a signal (the limit's SIGKILL) as signaled and timedOut, a binary that
// never started as the zero outcome.
func TestRunBin(t *testing.T) {
	for _, c := range []struct {
		name  string
		bin   string
		args  []string
		limit time.Duration
		want  outcome
	}{
		{"clean exit", "sh", []string{"-c", "exit 0"}, time.Minute, outcome{exited: true, code: 0}},
		{"non-zero exit", "sh", []string{"-c", "exit 3"}, time.Minute, outcome{exited: true, code: 3}},
		{"over the limit", "sh", []string{"-c", "sleep 2"}, 100 * time.Millisecond, outcome{exited: false, code: -1, signaled: true, timedOut: true}},
		{"never starts", "/no/such/binary", nil, time.Minute, outcome{}},
	} {
		if got := runBin(t.TempDir(), c.limit, nil, c.bin, c.args...); got != c.want {
			t.Errorf("%s: runBin = %+v, want %+v", c.name, got, c.want)
		}
	}
}

// runBin adds env to the binary's environment on top of the parent's, so a
// switched run selects its mutant by TODD_MUTANT without losing the rest.
func TestRunBinEnv(t *testing.T) {
	got := runBin(t.TempDir(), time.Minute, []string{"TODD_MUTANT=5"}, "sh", "-c", `test "$TODD_MUTANT" = 5`)
	if want := (outcome{exited: true, code: 0}); got != want {
		t.Errorf("runBin did not pass env: got %+v, want %+v", got, want)
	}
}

// The limit kills the whole process group, so a child the run started dies
// with it. A child the kill misses (the minus sign dropped, so only the
// leader dies) is merely orphaned and lives on to write its marker; the
// group kill reaches it first, so the marker never appears.
func TestRunBinGroupKill(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "survived")
	runBin(dir, 100*time.Millisecond, nil, "sh", "-c", "(sleep 1; : > "+marker+") & wait")
	for range 50 { // ~1.5s, well past the child's 1s if it lives
		time.Sleep(30 * time.Millisecond)
		if _, err := os.Stat(marker); err == nil {
			t.Fatal("a child outlived the limit: the group kill did not reach it")
		}
	}
}

// runBin runs the binary in dir, so a relative path the command names
// resolves there.
func TestRunBinUsesDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "here"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := runBin(dir, time.Minute, nil, "sh", "-c", "test -f here"), (outcome{exited: true, code: 0}); got != want {
		t.Errorf("runBin did not run in dir: got %+v, want %+v", got, want)
	}
}

// main reads the plan, listing and config todd wrote under .todd-passone,
// builds each mutant from its overlay and runs it, and writes mutago's report
// to .todd-passone/report.json: a mutant its tests catch is killed, one they
// miss escaped, one that does not compile left out.
func TestPassOne(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	orig := filepath.Join(dir, "calc", "calc.go")
	ov := func(n string) string { return filepath.Join(dir, ".todd-passone", "overlays", n+".go") }
	files := map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Unused() int { return 1 }\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatalf(\"Add = %d\", Add(1, 2))\n\t}\n}\n",
		// A mutant its test catches, one it misses, one that does not compile.
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Add(a, b int) int { return a - b }\n\nfunc Unused() int { return 1 }\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Unused() int { return 2 }\n",
		".todd-passone/overlays/3.go":   "package calc\n\nfunc Add(a, b int) int { return a + }\n\nfunc Unused() int { return 1 }\n",
		".todd-passone/overlays/1.json": fmt.Sprintf(`{"Replace":{%q:%q}}`, orig, ov("1")),
		".todd-passone/overlays/2.json": fmt.Sprintf(`{"Replace":{%q:%q}}`, orig, ov("2")),
		".todd-passone/overlays/3.json": fmt.Sprintf(`{"Replace":{%q:%q}}`, orig, ov("3")),
		".todd-passone/config.json":     `{"Pkg":"calc","Workers":1}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"m1","limit_ms":120000},{"n":2,"mutant":"m2","limit_ms":120000},{"n":3,"mutant":"m3","limit_ms":120000}]`,
		".todd-passone/listing.json":    `[{"ID":"m1","Diff":"d1"},{"ID":"m2","Diff":"d2"},{"ID":"m3","Diff":"d3"}]`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)

	main()

	b, err := os.ReadFile(filepath.Join(dir, ".todd-passone", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("report %q: %v", b, err)
	}
	want := report{
		Killed:  []entry{raw(`{"ID":"m1","Diff":"d1"}`)},
		Escaped: []entry{raw(`{"ID":"m2","Diff":"d2"}`)},
		// All three overlays fall back — two are non-boolean expressions and one
		// does not re-parse — so the one build switches nothing and each mutant
		// builds on its own.
		OwnBuilds: 3,
	}
	got.TypeCheckMs = 0 // wall time is not deterministic; these tests pin the rest
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// On the one-build path a switchable mutant runs against the single build
// through switched (#1118): overlay 1 flips a boolean comparison the planner
// folds into one build, so the mutant runs against that binary selected by
// TODD_MUTANT; overlay 2 changes a package-level const, which the planner
// cannot switch, so it builds on its own. Both are killed, and the report
// counts the one own-build fallback.
func TestPassOneSwitched(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Positive(n int) bool { return n > 0 }\n\nconst Max = 100\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestPositive(t *testing.T) {\n\tif Positive(0) {\n\t\tt.Fatal(\"0 is not positive\")\n\t}\n}\n\nfunc TestMax(t *testing.T) {\n\tif Max != 100 {\n\t\tt.Fatalf(\"Max = %d\", Max)\n\t}\n}\n",
		// A switchable comparison, and a const the planner cannot switch.
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Positive(n int) bool { return n >= 0 }\n\nconst Max = 100\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Positive(n int) bool { return n > 0 }\n\nconst Max = 101\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/config.json":     `{"Pkg":"calc","Workers":1}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"m1","limit_ms":120000},{"n":2,"mutant":"m2","limit_ms":120000}]`,
		".todd-passone/listing.json":    `[{"ID":"m1","Diff":"d1"},{"ID":"m2","Diff":"d2"}]`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)
	main()

	b, err := os.ReadFile(filepath.Join(dir, ".todd-passone", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("report %q: %v", b, err)
	}
	want := report{
		Killed:    []entry{raw(`{"ID":"m1","Diff":"d1"}`), raw(`{"ID":"m2","Diff":"d2"}`)},
		OwnBuilds: 1,
	}
	got.TypeCheckMs = 0 // wall time is not deterministic; these tests pin the rest
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// With the overlay JSON's paths relative, not absolute, go resolves them
// against its working directory — the shadow root — so the core can write
// them without knowing the shadow's path (#1090). Same plan and report as
// TestPassOne, overlays keyed by the package-relative source path.
func TestPassOneRelativeOverlays(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Unused() int { return 1 }\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatalf(\"Add = %d\", Add(1, 2))\n\t}\n}\n",
		// A mutant its test catches, one it misses, one that does not compile.
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Add(a, b int) int { return a - b }\n\nfunc Unused() int { return 1 }\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Unused() int { return 2 }\n",
		".todd-passone/overlays/3.go":   "package calc\n\nfunc Add(a, b int) int { return a + }\n\nfunc Unused() int { return 1 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/overlays/3.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/3.go"}}`,
		".todd-passone/config.json":     `{"Pkg":"calc","Workers":1}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"m1","limit_ms":120000},{"n":2,"mutant":"m2","limit_ms":120000},{"n":3,"mutant":"m3","limit_ms":120000}]`,
		".todd-passone/listing.json":    `[{"ID":"m1","Diff":"d1"},{"ID":"m2","Diff":"d2"},{"ID":"m3","Diff":"d3"}]`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(dir)
	main()

	b, err := os.ReadFile(filepath.Join(dir, ".todd-passone", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("report %q: %v", b, err)
	}
	want := report{
		Killed:  []entry{raw(`{"ID":"m1","Diff":"d1"}`)},
		Escaped: []entry{raw(`{"ID":"m2","Diff":"d2"}`)},
		// The same three fall-backs as TestPassOne: each mutant builds on its own.
		OwnBuilds: 3,
	}
	got.TypeCheckMs = 0 // wall time is not deterministic; these tests pin the rest
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// A mutant that times out reruns alone inside the helper (#1092): overlay 1
// makes Loop never terminate, so its test hangs and it times out in the queue
// and again alone — a detection (killed). Overlay 2 makes Slow sleep past the
// limit on its first run, writing a marker first, then return fast once the
// marker exists; the queue run times out and the rerun alone passes, so the
// mutant escapes. The baseline is unmutated, so it does neither. The report
// counts both reruns.
func TestPassOneTimeoutRerun(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Loop(n int) int {\n\ts := 0\n\tfor i := 0; i < n; i++ {\n\t\ts += i\n\t}\n\treturn s\n}\n\nfunc Slow() int { return 1 }\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestLoop(t *testing.T) {\n\tif Loop(3) != 3 {\n\t\tt.Fatal(\"Loop\")\n\t}\n}\n\nfunc TestSlow(t *testing.T) {\n\tif Slow() != 1 {\n\t\tt.Fatal(\"Slow\")\n\t}\n}\n",
		// Overlay 1 makes Loop count down so it never terminates; overlay 2 makes
		// Slow sleep past the limit the first time, after writing a marker, then
		// return fast once the marker exists (Slow still returns 1, so TestSlow
		// never detects it, it only times out once).
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Loop(n int) int {\n\ts := 0\n\tfor i := 0; i < n; i-- {\n\t\ts += i\n\t}\n\treturn s\n}\n\nfunc Slow() int { return 1 }\n",
		".todd-passone/overlays/2.go":   "package calc\n\nimport (\n\t\"os\"\n\t\"time\"\n)\n\nfunc Loop(n int) int {\n\ts := 0\n\tfor i := 0; i < n; i++ {\n\t\ts += i\n\t}\n\treturn s\n}\n\nfunc Slow() int {\n\tif _, err := os.Stat(\"slow.marker\"); err != nil {\n\t\t_ = os.WriteFile(\"slow.marker\", nil, 0o644)\n\t\ttime.Sleep(4 * time.Second)\n\t}\n\treturn 1\n}\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/config.json":     `{"Pkg":"calc","Workers":1}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"loop","limit_ms":1000},{"n":2,"mutant":"slow","limit_ms":1000}]`,
		".todd-passone/listing.json":    `[{"ID":"loop","Diff":"d1"},{"ID":"slow","Diff":"d2"}]`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)
	main()

	b, err := os.ReadFile(filepath.Join(dir, ".todd-passone", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("report %q: %v", b, err)
	}
	want := report{
		Killed:  []entry{raw(`{"ID":"loop","Diff":"d1"}`)},
		Escaped: []entry{raw(`{"ID":"slow","Diff":"d2"}`)},
		Reruns:  2,
		// Overlay 1 mutates a for-post i++, a statement in a header slot the
		// planner leaves for its own build, so the one build compiles and each
		// mutant falls back to its own build.
		OwnBuilds: 2,
	}
	got.TypeCheckMs = 0 // wall time is not deterministic; these tests pin the rest
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// main writes a problem (a red baseline, an unusable input) to stderr and
// exits non-zero, leaving no report; the green path stays exit-free so
// TestPassOne can call main() in-process. Re-exec the test binary to pin it.
func TestMainExitsOnProblem(t *testing.T) {
	if os.Getenv("TODD_PASSONE_REEXEC") == "1" {
		main() // a dir with no .todd-passone, so inputs() reports a problem
		return
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMainExitsOnProblem$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TODD_PASSONE_REEXEC=1")
	out, _ := cmd.CombinedOutput()

	if code := cmd.ProcessState.ExitCode(); code != 1 {
		t.Fatalf("exit code %d, output %s; want 1 on a problem", code, out)
	}
	if !strings.Contains(string(out), "todd:") {
		t.Errorf("output %q; want the problem printed", out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".todd-passone", "report.json")); !os.IsNotExist(err) {
		t.Errorf("report.json exists (stat err %v); want none on a problem", err)
	}
}

// A baseline whose tests fail unmutated is a problem, so no mutant runs.
func TestRealBaselineRed(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	for _, f := range []struct{ name, content string }{
		{"go.mod", "module example.com/m\n\ngo 1.24\n"},
		{"bad/bad.go", "package bad\n"},
		{"bad/bad_test.go", "package bad\n\nimport \"testing\"\n\nfunc TestBad(t *testing.T) { t.Fatal(\"red\") }\n"},
	} {
		p := filepath.Join(dir, f.name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	if realBaseline("bad") == "" {
		t.Error("a red baseline: want a problem")
	}
}

// A mutant whose overlay todd did not write errored, not skipped: a skipped
// mutant is left out of the report, so a missing overlay would drop it
// silently (fail-open), while erroring surfaces it (todd reruns it).
func TestMutantMissingOverlay(t *testing.T) {
	if got := realRunner(t.TempDir()).mutant(mutant{N: 1, ID: "a"}, entry{}, "calc"); got != "errored" {
		t.Errorf("missing overlay: got %q, want errored", got)
	}
}

// inputs reads the config, plan and listing todd wrote under .todd-passone. An
// unreadable or corrupt input, or a worker count below one (which would wedge
// the pool), is a problem the helper reports rather than running a vacuous or
// deadlocked plan.
func TestInputs(t *testing.T) {
	write := func(t *testing.T, files map[string]string) {
		dir := t.TempDir()
		for name, content := range files {
			p := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Chdir(dir)
	}
	ok := map[string]string{
		".todd-passone/config.json":  `{"Pkg":"calc","Workers":1}`,
		".todd-passone/plan.json":    `[{"n":1,"mutant":"a"}]`,
		".todd-passone/listing.json": `[{"ID":"a"}]`,
	}
	with := func(over map[string]string) map[string]string {
		m := map[string]string{}
		for k, v := range ok {
			m[k] = v
		}
		for k, v := range over {
			m[k] = v
		}
		return m
	}

	t.Run("valid", func(t *testing.T) {
		write(t, ok)
		cfg, plan, listing, problem := inputs()
		if problem != "" {
			t.Fatalf("valid inputs: problem %q", problem)
		}
		if cfg.Pkg != "calc" || cfg.Workers != 1 || len(plan) != 1 || len(listing) != 1 {
			t.Errorf("decoded cfg=%+v plan=%+v listing=%+v", cfg, plan, listing)
		}
	})
	t.Run("missing plan", func(t *testing.T) {
		m := with(nil)
		delete(m, ".todd-passone/plan.json")
		write(t, m)
		if _, _, _, problem := inputs(); problem == "" {
			t.Error("missing plan.json: want a problem")
		}
	})
	t.Run("corrupt listing", func(t *testing.T) {
		write(t, with(map[string]string{".todd-passone/listing.json": `{not json`}))
		if _, _, _, problem := inputs(); problem == "" {
			t.Error("corrupt listing.json: want a problem")
		}
	})
	t.Run("too few workers", func(t *testing.T) {
		write(t, with(map[string]string{".todd-passone/config.json": `{"Pkg":"calc","Workers":0}`}))
		if _, _, _, problem := inputs(); problem == "" {
			t.Error("zero workers: want a problem")
		}
	})
}
