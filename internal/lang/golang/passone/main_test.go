package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

// selection turns the plan's tests into a -test.run regex; nil is every test.
func TestSelection(t *testing.T) {
	if got := selection(nil); got != "" {
		t.Errorf("nil tests: got %q, want \"\" (all)", got)
	}
	if got := selection([]string{"TestA", "TestB"}); got != "^(TestA|TestB)$" {
		t.Errorf("got %q", got)
	}
}

// verdict reads a run's outcome from its ProcessState into mutago's
// categories: a test binary that exited 0 escaped, one a signal or todd's
// limit ended errored (todd reruns it alone), one that exited non-zero
// killed.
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
		{"timed out", outcome{timedOut: true}, "errored"},
		{"neither exited nor signaled", outcome{}, "killed"},
	} {
		if got := verdict(c.o); got != c.want {
			t.Errorf("%s: verdict(%+v) = %q, want %q", c.name, c.o, got, c.want)
		}
	}
}

// assemble puts each mutant in mutago's report by its verdict, with its
// listing entry (its diff included, so an errored mutant is read, not
// fail-closed); a skipped mutant (one that does not compile) is left out.
func TestAssemble(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}, {N: 4, ID: "d"}}
	byID := map[string]entry{
		"a": {ID: "a", Diff: "da"}, "b": {ID: "b", Diff: "db"},
		"c": {ID: "c", Diff: "dc"}, "d": {ID: "d", Diff: "dd"},
	}

	got := assemble(plan, byID, []string{"killed", "escaped", "errored", "skipped"})

	want := report{
		Killed:  []entry{{ID: "a", Diff: "da"}},
		Escaped: []entry{{ID: "b", Diff: "db"}},
		Errored: []entry{{ID: "c", Diff: "dc"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// run gates on a baseline run of the unmutated package, then runs each
// mutant against its tests and assembles the report.
func TestRun(t *testing.T) {
	plan := []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}}
	listing := []entry{{ID: "a", Diff: "da"}, {ID: "b", Diff: "db"}, {ID: "c", Diff: "dc"}}
	verdicts := map[string]string{"a": "killed", "b": "escaped", "c": "errored"}
	rr := runner{
		baseline: func(string) string { return "" },
		mutant:   func(m mutant, _ entry, _ string) string { return verdicts[m.ID] },
	}

	rep, problem := run(plan, listing, "calc", 2, rr)

	want := report{
		Killed:  []entry{{ID: "a", Diff: "da"}},
		Escaped: []entry{{ID: "b", Diff: "db"}},
		Errored: []entry{{ID: "c", Diff: "dc"}},
	}
	if problem != "" || !reflect.DeepEqual(rep, want) {
		t.Errorf("got %+v (%q), want %+v", rep, problem, want)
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
		if got := runBin(t.TempDir(), c.limit, c.bin, c.args...); got != c.want {
			t.Errorf("%s: runBin = %+v, want %+v", c.name, got, c.want)
		}
	}
}

// The limit kills the whole process group, so a child the run started dies
// with it. A child the kill misses (the minus sign dropped, so only the
// leader dies) is merely orphaned and lives on to write its marker; the
// group kill reaches it first, so the marker never appears.
func TestRunBinGroupKill(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "survived")
	runBin(dir, 100*time.Millisecond, "sh", "-c", "(sleep 1; : > "+marker+") & wait")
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
	if got, want := runBin(dir, time.Minute, "sh", "-c", "test -f here"), (outcome{exited: true, code: 0}); got != want {
		t.Errorf("runBin did not run in dir: got %+v, want %+v", got, want)
	}
}
