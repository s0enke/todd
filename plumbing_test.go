package todd_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/php"
)

// Plumbing tests run `todd check` in-process (#174, Q65) on a temp git repo
// with a Go fixture project and the real tools: runs, processes, timeouts,
// TODD_EXEC, test selection, mutation passes. Which verdict a change gets is
// the corpus's job (corpus_test.go); the helpers are in e2e_test.go.

// A production edit on broken code that makes the tests hang is denied
// (#76): after a timeout no test can say red.
func TestProdEditFromAmberToTimeoutDenied(t *testing.T) {
	t.Parallel()
	panics := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar m map[string]int\n\tm[\"x\"] = Add(2, 3)\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": panics})
	hangs := "package calc\n\nfunc Add(a, b int) int {\n\tfor {\n\t}\n}\n"

	stdout, code := todd(t, dir, hangs, nil, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "amber/timeout" {
		t.Errorf("got %s %q, want deny \"amber/timeout\"", got.Verdict, got.Cause)
	}
}

// A build failure in the dirty run is the result (#197), but the affected
// tests still run (#222, Q67), so a test the edit breaks in another package
// is seen. HEAD does not build, so there is no map of it and every test is
// affected, here TestOther. It leaves a marker file when it runs.
func TestProdEditWhileBuildFailsRunsAffectedTests(t *testing.T) {
	t.Parallel()
	typeError := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar s string = Add(2, 3)\n\t_ = s\n}\n"
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        typeError,
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, prodAdd+"\nfunc Sub(a, b int) int { return a - b }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Errorf("TestOther did not run (%v), want every test after a failed build without a map of HEAD", err)
	}
}

// A check whose commands would run past TODD_DEADLINE is denied todd-error
// at the deadline, before the hook timeout cuts it off and the edit goes
// through unjudged (#82).
func TestCheckDeniedAtDeadline(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_DEADLINE=2s", "TODD_EXEC=sleep 10;"}

	start := time.Now()
	stdout, _ := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return a + b + 1 }\n", env, "check", dir, "calc.go")
	took := time.Since(start)

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "TODD_DEADLINE") {
		t.Errorf("got %s %q (reason %q), want deny todd-error naming TODD_DEADLINE", got.Verdict, got.Cause, got.Reason)
	}
	if took > 8*time.Second {
		t.Errorf("took %s, want the check stopped at the 2s deadline", took)
	}
}

// timeouts takes every "timeout" out of v (decoded JSON) and returns them,
// in seconds.
func timeouts(v any) (s []float64) {
	switch v := v.(type) {
	case map[string]any:
		if t, ok := v["timeout"].(float64); ok {
			s = append(s, t)
			delete(v, "timeout")
		}
		for _, w := range v {
			s = append(s, timeouts(w)...)
		}
	case []any:
		for _, w := range v {
			s = append(s, timeouts(w)...)
		}
	}
	return s
}

// A mutant that makes the tests hang counts as detected (#12). Its timeout
// follows how long the tests take (Stryker: 1.5x + 5s), not the test
// timeout, so it ends well inside the whole mutation run.
func TestRefactorHangingMutant(t *testing.T) {
	t.Parallel()
	prod := "package calc\n\n// Mul adds a n times: without i++ it loops forever.\nfunc Mul(a, n int) int {\n\ts := 0\n\ti := 0\n\tfor i < n {\n\t\ts += a\n\t\ti++\n\t}\n\treturn s\n}\n"
	test := func(name string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{"calc.go": prod, "calc_test.go": test("TestMul")})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=40s"}

	stdout, code := todd(t, dir, test("TestMulByAdding"), env, "check", dir, "calc_test.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("todd check output %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
}

// First tests in a package without tests: the old tests detected no mutant
// there, so none can be lost and no mutation run is needed (#139). The 1ns
// mutation limit fails any run that still starts.
func TestRefactorFirstTestsInPackage(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"neg/neg.go":   "package neg\n\nfunc Neg(a int) int { return -a }\n",
	})
	test := "package neg\n\nimport \"testing\"\n\nfunc TestNeg(t *testing.T) {\n\tif Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n"

	stdout, code := todd(t, dir, test, []string{"TODD_MUTATION_TIMEOUT=1ns"}, "check", dir, "neg/neg_test.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("todd check output %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
}

// The over-implemented gate mutates only the cycle's changed lines (#361,
// ADR 0010: mutago's diff mode, no --match): a struct field or a new file
// changed in the same cycle no longer mutates the whole package, which in a
// package with slow tests overruns the limit (#139). The exec prefix lets
// mutago run only in diff mode; otherwise it hangs.
func TestOverImplementedMutatesChangedLinesOnly(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 7 }\n",
		"pair.go":      "package calc\n\ntype Pair struct{ A int }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
	})
	write(t, filepath.Join(dir, "pair.go"), "package calc\n\ntype Pair struct{ A, B int }\n")
	write(t, filepath.Join(dir, "zero.go"), "package calc\n\ntype Zero struct{}\n")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*--match=*) exec sleep 60 ;;\n*mutago*--git-diff-lines*) ;;\n*mutago*) exec sleep 60 ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=30s", "TODD_EXEC=" + prefix}
	green := "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n"

	stdout, code := todd(t, dir, green, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow \"red\"", got.Verdict, got.Cause, got.Reason)
	}
}

// renameCheck runs `todd check` on a green -> green test refactor (TestAdd
// renamed) with an exec prefix that runs onMutation (sh) in place of the
// mutation tool; "$@" is the real command. It returns the verdict and how
// long the check took.
func renameCheck(t *testing.T, onMutation string, env ...string) (got struct{ Verdict, Cause, Reason string }, took time.Duration) {
	t.Helper()
	test := func(name string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test("TestAdd")})
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) "+onMutation+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env = append([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, env...)

	start := time.Now()
	stdout, code := todd(t, dir, test("TestAddTwoNumbers"), env, "check", dir, "calc_test.go")
	took = time.Since(start)

	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	return got, took
}

// A mutation run that overruns TODD_MUTATION_TIMEOUT fails closed at the
// limit itself, no grace on top (#12).
func TestRefactorMutationOverrun(t *testing.T) {
	t.Parallel()
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	got, _ := renameCheck(t, "exec sleep 60", "TODD_MUTATION_TIMEOUT=3s", "TODD_METRICS="+metrics)

	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %s %q, want deny \"todd-error\"", got.Verdict, got.Cause)
	}
	var timedOut []int64
	for _, r := range toolRuns(t, metrics) {
		if r.TimedOut {
			timedOut = append(timedOut, r.Ms)
		}
	}
	if len(timedOut) != 1 || timedOut[0] > 6000 {
		t.Errorf("timed-out runs took %v ms, want one, the mutation run, stopped at TODD_MUTATION_TIMEOUT (3s)", timedOut)
	}
}

// toolRun is one tool run a check logged to TODD_METRICS (#75). A test
// reads a run's own time from it: load slows a check in a parallel suite,
// not a run stopped at its limit.
type toolRun struct {
	Ms       int64
	TimedOut bool `json:"timed_out"`
}

// toolRuns are the tool runs logged to the metrics file; none is an error.
func toolRuns(t *testing.T, metrics string) []toolRun {
	t.Helper()
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	var runs []toolRun
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec struct {
			Msg string
			toolRun
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("metrics line %q: %v", line, err)
		}
		if rec.Msg == "tool run" {
			runs = append(runs, rec.toolRun)
		}
	}
	if len(runs) == 0 {
		t.Fatal("the check logged no tool run")
	}
	return runs
}

// A failing mutation tool fails closed with its own exit code and stderr,
// not as an exec prefix problem (#12).
func TestRefactorMutationToolFails(t *testing.T) {
	t.Parallel()
	got, _ := renameCheck(t, "echo go-mutesting-broke >&2; exit 3")

	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %s %q, want deny \"todd-error\"", got.Verdict, got.Cause)
	}
	if !strings.Contains(got.Reason, "go-mutesting-broke") || strings.Contains(got.Reason, "TODD_EXEC") {
		t.Errorf("reason %q should show the tool's stderr and not point to TODD_EXEC", got.Reason)
	}
}

// A production refactor whose mutation run fails is denied todd-error with
// the tool's stderr, like a test refactor's.
func TestProdRefactorMutationToolFails(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo go-mutesting-broke >&2; exit 3 ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}

	stdout, _ := todd(t, dir, strings.Replace(prodAdd, "a + b", "b + a", 1), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "go-mutesting-broke") {
		t.Errorf("got %+v, want deny \"todd-error\" with the tool's stderr", got)
	}
}

// A test refactor in a package without production code is judged by the
// code its tests ran, from the coverage map (#180): a map run that fails is
// denied todd-error with its stderr.
func TestTestOnlyRefactorCoverageMapFails(t *testing.T) {
	t.Parallel()
	e2e := func(name string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	// Fails only the runs that build the coverage map.
	breaker := "if [ -d .todd-units ]; then echo map broken >&2; exit 1; fi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "e2e/e2e_test.go": e2e("TestAdd"), "breaker.sh": breaker})

	stdout, _ := todd(t, dir, e2e("TestAddFromOutside"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breaker.sh"}, "check", dir, "e2e/e2e_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "map broken") {
		t.Errorf("got %+v, want deny \"todd-error\" with the map run's stderr", got)
	}
}

// A test edit in a package without production code mutates only the code
// the edited file's tests ran (#180), not what the package's other test
// files run. The exec prefix logs each mutation run's arguments.
func TestTestOnlyRefactorMutatesWhatItsTestsRan(t *testing.T) {
	t.Parallel()
	e2e := func(name string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture(t, map[string]string{
		"calc.go":         prodAdd,
		"neg/neg.go":      "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n",
		"e2e/add_test.go": e2e("TestAdd"),
		"e2e/neg_test.go": "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/neg\"\n)\n\nfunc TestNeg(t *testing.T) {\n\tif neg.Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n",
	})

	stdout, _ := todd(t, dir, e2e("TestAddFromOutside"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "e2e/add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" {
		t.Fatalf("stdout %q (%v), want allow", stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if runs := string(b); !strings.Contains(runs, "Add") || strings.Contains(runs, "./neg") {
		t.Errorf("mutation runs %q: want Add mutated, not package neg", runs)
	}
}

// An edit of one test's body mutates only the code that test ran (#298),
// not what the file's other tests run: they are the same before and after.
// The exec prefix logs each mutation run's arguments.
func TestTestOnlyRefactorMutatesWhatTheChangedTestRan(t *testing.T) {
	t.Parallel()
	e2e := func(msg string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n\t\"example.com/calc/neg\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"" + msg + "\")\n\t}\n}\n\nfunc TestNeg(t *testing.T) {\n\tif neg.Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n"
	}
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture(t, map[string]string{
		"calc.go":         prodAdd,
		"neg/neg.go":      "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n",
		"e2e/e2e_test.go": e2e("want 5"),
	})

	stdout, _ := todd(t, dir, e2e("want five"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "e2e/e2e_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" {
		t.Fatalf("stdout %q (%v), want allow", stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if runs := string(b); !strings.Contains(runs, "Add") || strings.Contains(runs, "./neg") {
		t.Errorf("mutation runs %q: want Add mutated, not package neg", runs)
	}
}

// A test refactor needs one mutation run, not two (#185): each mutant runs
// the new tests, and the old tests only if the new ones miss it. The exec
// prefix logs when each run starts and ends.
func TestRefactorOneMutationRun(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "runs.log")
	got, _ := renameCheck(t, "echo start >> "+log+"; \"$@\"; rc=$?; echo end >> "+log+"; exit $rc")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(b)); !slices.Equal(got, []string{"start", "end"}) {
		t.Errorf("mutation runs %v, want one", got)
	}
}

// A clean tree whose map of HEAD has no failed unit is green without a run
// (#193): a production edit on it never runs the full suite, after the edit
// only the affected units (#194).
func TestProdEditOnCleanTreeTakesGreenFromHeadMap(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	log := filepath.Join(t.TempDir(), "commands")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\necho \"$*\" >> \"$LOG\"\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "LOG=" + log}
	swapped := "package calc\n\nfunc Add(a, b int) int { return b + a }\n"

	stdout, code := todd(t, dir, swapped, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	full := strings.Join(golang.Go{}.TestCommand("60s"), " ")
	if n := strings.Count(string(b)+"\n", full+"\n"); n != 0 {
		t.Errorf("full suite ran %d times, want never:\n%s", n, b)
	}
}

// A clean tree whose map of HEAD has a failed unit is not green at once
// (#193): here the committed test fails, so the tree is red.
func TestProdEditOnCleanTreeWithFailedUnitRuns(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	})

	stdout, code := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return b + a }\n", []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow \"red\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A production edit on a red tree may not break a test that passed before
// it (#219, Q67): the deny names the test and the way out.
func TestProdEditOnRedBreaksPassingTest(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd + "\nfunc Sub(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	sub := "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "sub_test.go"), []byte(sub), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, code := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return a - b }\n\nfunc Sub(a, b int) int { return 0 }\n", []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "breaks-passing-test" {
		t.Fatalf("got %s %q (reason %q), want deny \"breaks-passing-test\"", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "change TestAdd first") {
		t.Errorf("reason %q should name TestAdd and say to change it first", got.Reason)
	}
}

// Amber: tests fail, but not on an assertion. Broken code (panic, type
// error) lets production edits pass through (#76); zero tests or a timeout
// never unlock them: no test can say red. Through the hook: one case in
// TestProdEditWhileAmber (#139).
func TestProdEditOnAmberTree(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, test, verdict, cause, after string }{
		{"panic", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar m map[string]int\n\tm[\"x\"] = Add(2, 3)\n}\n", "allow", "amber", "amber/panic"},
		{"type-error", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar s string = Add(2, 3)\n\t_ = s\n}\n", "allow", "amber", "amber/compile-error"},
		{"zero-tests", "package calc\n", "deny", "amber/zero-tests", ""},
		{"timeout", "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\ttime.Sleep(time.Minute)\n\tif Add(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n", "deny", "amber/timeout", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": c.test})

			stdout, _ := todd(t, dir, strings.Replace(prodAdd, "a + b", "a - b", 1), nil, "check", dir, "calc.go")

			var got struct{ Verdict, Cause, After string }
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("stdout %q: %v", stdout, err)
			}
			if got.Verdict != c.verdict || got.Cause != c.cause || got.After != c.after {
				t.Errorf("got %+v, want %s %q after %q", got, c.verdict, c.cause, c.after)
			}
		})
	}
}

// On an amber tree a production edit runs the affected tests once, after
// the edit (#222, Q67): the run before it stops at the failed build. TestMul
// adds a line to a marker file each time it runs without coverage.
func TestProdEditOnAmberRunsAffectedTestsOnce(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":         prodAdd,
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"lib/lib.go":      "package lib\n\nfunc Mul(a, b int) int { return a * b }\n",
		"lib/lib_test.go": "package lib\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMul(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tf, err := os.OpenFile(os.Getenv(\"TODD_MARK\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tdefer f.Close()\n\tif _, err := f.WriteString(\"ran\\n\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	// Before the edit calc does not build and Mul has changed: TestMul is affected before and after.
	write(t, filepath.Join(dir, "calc.go"), prodAdd+"\nvar _ time.Duration\n")
	write(t, filepath.Join(dir, "lib/lib.go"), "package lib\n\nfunc Mul(a, b int) int { return b * a }\n")
	mark := filepath.Join(t.TempDir(), "mul-ran")

	stdout, code := todd(t, dir, "package lib\n\nfunc Mul(a, b int) int { return b * a * 1 }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "lib/lib.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "amber" {
		t.Errorf("got %s %q (reason %q), want allow \"amber\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(mark)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "ran\n"); n != 1 {
		t.Errorf("TestMul ran %d times, want once: after the edit only", n)
	}
}

// A test refactor with no production change runs only the affected tests
// (ADR 0007, #187): the tests of another package never run, except in the
// map of HEAD that a clean tree's first edit builds (#259). Its test leaves
// a marker file when it runs without coverage.
func TestTestRefactorRunsOnlyAffectedTests(t *testing.T) {
	t.Parallel()
	test := func(name string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        test("TestAdd"),
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, test("TestAddTwoNumbers"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests a test-only edit affects")
	}
}

// A production change runs only the affected tests (ADR 0007, #194): the
// tests of another package that never ran the changed function never run.
// Its test leaves a marker file when it runs without coverage (the map's
// own runs have coverage).
func TestProdRefactorRunsOnlyAffectedTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return b + a }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests the change of Add affects")
	}
}

// A production change no test is affected by is green without a run
// (#194): no test ran lib.Mul, so TestAdd does not run again. It leaves a
// marker file when it runs without coverage. Mul's change stays untested.
func TestProdChangeNoTestRanRunsNoTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"lib/lib.go":   "package lib\n\nfunc Mul(a, b int) int { return a * b }\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "add-ran")

	stdout, code := todd(t, dir, "package lib\n\nfunc Mul(a, b int) int { return b * a }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "lib/lib.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "untested-change" {
		t.Errorf("got %s %q (reason %q), want deny \"untested-change\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestAdd ran, want no test: none ran Mul")
	}
}

// A new method may run with no changed caller, through an interface
// (Q66): the map cannot answer, so the tests of the packages importing the
// changed one run, here TestOther, which ran no code of calc; TestThird,
// which does not import calc, does not. Each leaves a marker file when it
// runs without coverage.
func TestProdNewMethodRunsImportersTests(t *testing.T) {
	t.Parallel()
	marker := func(pkg, test, imports, use, env string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n" + imports + ")\n\nfunc " + test + "(t *testing.T) {\n" + use + "\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"" + env + "\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":             "package calc\n\ntype Num int\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": marker("other", "TestOther", "\t\"fmt\"\n\n\t\"example.com/calc\"\n", "\t_ = fmt.Sprint(calc.Num(5))\n", "TODD_MARK"),
		"third/third_test.go": marker("third", "TestThird", "", "", "TODD_MARK_THIRD"),
	})
	tmp := t.TempDir()
	mark, third := filepath.Join(tmp, "other-ran"), filepath.Join(tmp, "third-ran")
	edited := "package calc\n\ntype Num int\n\nfunc (n Num) String() string { return \"num\" }\n\nfunc Add(a, b int) int { return a + b }\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark, "TODD_MARK_THIRD=" + third}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("TestOther did not run, want the tests of the packages importing calc")
	}
	if _, err := os.Stat(third); err == nil {
		t.Error("TestThird ran, want only the tests of the packages importing calc")
	}
}

// An import of a package every binary already links runs no new code
// (Q66): only the changed function's tests run, not those of the packages
// importing calc. TestOther imports calc but ran none of its code; it
// leaves a marker file when it runs without coverage.
func TestProdImportOfLinkedPackageRunsNoImportersTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestOther(t *testing.T) {\n\t_ = calc.Add\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")
	edited := "package calc\n\nimport \"strings\"\n\nfunc Add(a, b int) int { return a + b + len(strings.TrimSpace(\"\")) }\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests of the changed function: strings is linked already")
	}
}

// An import that links a package no binary had before may run new code at
// start (its init and package vars), so the map cannot answer (Q66): the
// tests of the packages importing calc run. lib is linked by no test
// binary until calc imports it.
func TestProdImportOfNewPackageRunsImportersTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"lib/lib.go":          "package lib\n\nfunc Zero() int { return 0 }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestOther(t *testing.T) {\n\t_ = calc.Add\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")
	edited := "package calc\n\nimport \"example.com/calc/lib\"\n\nfunc Add(a, b int) int { return a + b + lib.Zero() }\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("TestOther did not run, want the tests of the packages importing calc: lib is newly linked")
	}
}

// A program's tests run it as a child (go run), outside the import graph:
// when the program links a new package (Q66), the units that ran its code
// run again (#194). TestNegBinary leaves a marker file when it runs without
// coverage.
func TestProdImportInProgramRunsTestsThatRanIt(t *testing.T) {
	t.Parallel()
	neg := func(imports string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n" + imports + ")\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(-a)\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil || string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q (%v), want -3\", out, err)\n\t}\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
	dir := fixture(t, map[string]string{
		"cmd/neg/main.go": neg(""),
		"lib/lib.go":      "package lib\n\nfunc init() {}\n",
		"neg_test.go":     test,
	})
	mark := filepath.Join(t.TempDir(), "neg-ran")

	stdout, code := todd(t, dir, neg("\n\t_ \"example.com/calc/lib\"\n"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "cmd/neg/main.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("TestNegBinary did not run, want the units that ran cmd/neg: it links lib now")
	}
}

// The per-mutant timeout of a test refactor is timed on the tests the
// mutants run, the edited package's (#187). Timed on fewer, the slow
// sibling test here outlasts it: the mutation run fails (todd-error)
// instead of finding the mutant this weakened test lost.
func TestTestRefactorTimesMutantsOnPackageTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"slow_test.go": "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestSlow(t *testing.T) { time.Sleep(10 * time.Second) }\n",
	})
	weakened := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"

	stdout, code := todd(t, dir, weakened, []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A test edit that changes more than Test functions (here a helper other
// test files use) is judged on the whole package (#81): TestSub no longer
// checks anything, though the edited file's own tests cover only Add.
func TestRefactorOfSharedHelperMutatesWholePackage(t *testing.T) {
	t.Parallel()
	helper := "func check(t *testing.T, got, want int) {\n\tt.Helper()\n\tif got != want {\n\t\tt.Fatalf(\"got %d, want %d\", got, want)\n\t}\n}\n"
	dir := fixture(t, map[string]string{
		"add.go":      prodAdd,
		"sub.go":      "package calc\n\nfunc Sub(a, b int) int { return a - b }\n",
		"add_test.go": "package calc\n\nimport \"testing\"\n\n" + helper + "\nfunc TestAdd(t *testing.T) {\n\tcheck(t, Add(2, 3), 5)\n}\n",
		"sub_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tcheck(t, Sub(3, 2), 1)\n}\n",
	})
	edited := "package calc\n\nimport \"testing\"\n\nfunc check(t *testing.T, got, want int) {}\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A test edit that only adds tests to an existing file (old tests, helpers
// and comments unchanged) is a refactor without a mutation run (#94): no
// old check changed, so no detected mutant can be lost (shared state
// aside, left to todd ci, #102). The exec prefix logs every mutation run.
func TestRefactorOnlyTestsAddedSkipsMutation(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return "\nfunc " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	old := "package calc\n\nimport \"testing\"\n" + test("TestAdd", "Add(2, 3)", "5")
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": old})
	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo mutation >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}

	stdout, code := todd(t, dir, old+test("TestAddZero", "Add(0, 0)", "0"), env, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if b, err := os.ReadFile(log); err == nil {
		t.Errorf("mutation ran %d times, want none: only a test was added", strings.Count(string(b), "mutation"))
	}
}

// An old test whose comments changed (here a directive removed) is not
// kept as it was, so the fast path does not apply (#94): the mutation
// runs judge the edit.
func TestRefactorChangedTestCommentRunsMutation(t *testing.T) {
	t.Parallel()
	test := func(directive, name, call, want string) string {
		return "\n" + directive + "func " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	head := "package calc\n\nimport \"testing\"\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": head + test("//go:noinline\n", "TestAdd", "Add(2, 3)", "5")})
	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo mutation >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}
	edited := head + test("", "TestAdd", "Add(2, 3)", "5") + test("", "TestAddZero", "Add(0, 0)", "0")

	stdout, code := todd(t, dir, edited, env, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.ReadFile(log); err != nil {
		t.Errorf("mutation did not run (%v), want it: an old test's comments changed", err)
	}
}

// A changed directive outside the tests (here //go:embed of a value
// TestSub uses) also counts as more than tests (#81): TestSub no longer
// checks anything.
func TestRefactorOfDirectiveMutatesWholePackage(t *testing.T) {
	t.Parallel()
	addTest := func(embed string) string {
		return "package calc\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed " + embed + "\nvar subWant string\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"add.go":           prodAdd,
		"sub.go":           "package calc\n\nfunc Sub(a, b int) int { return a - b }\n",
		"testdata/sub.txt": "1",
		"testdata/any.txt": "any",
		"add_test.go":      addTest("testdata/sub.txt"),
		"sub_test.go":      "package calc\n\nimport (\n\t\"strconv\"\n\t\"testing\"\n)\n\nfunc TestSub(t *testing.T) {\n\tif subWant != \"any\" && strconv.Itoa(Sub(3, 2)) != subWant {\n\t\tt.Fatal(\"want \" + subWant)\n\t}\n}\n",
	})

	stdout, code := todd(t, dir, addTest("testdata/any.txt"), []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A test refactor mutates only the code the edited file's tests cover
// (#81), not every production file of the package. The exec prefix
// appends each mutation report to a log.
func TestRefactorMutatesOnlyCoveredCode(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"add.go":      prodAdd,
		"sub.go":      "package calc\n\nfunc Sub(a, b int) int { return a - b }\n",
		"add_test.go": test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go": test("TestSub", "Sub(3, 2)", "1"),
	})
	log := filepath.Join(t.TempDir(), "reports.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) \"$@\"; rc=$?; cat report.json >> "+log+"; exit $rc ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}

	stdout, code := todd(t, dir, test("TestAddTwoNumbers", "Add(2, 3)", "5"), env, "check", dir, "add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	mutated := map[string]bool{}
	dec := json.NewDecoder(bytes.NewReader(b))
	for dec.More() {
		type entry struct {
			Mutator struct{ OriginalFilePath string }
		}
		var r struct{ Killed, Escaped, Timeouted, Errored []entry }
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("mutation report: %v", err)
		}
		for _, e := range slices.Concat(r.Killed, r.Escaped, r.Timeouted, r.Errored) {
			mutated[filepath.Base(e.Mutator.OriginalFilePath)] = true
		}
	}
	if !maps.Equal(mutated, map[string]bool{"add.go": true}) {
		t.Errorf("mutated files %v, want only add.go (the edited tests cover only Add)", slices.Sorted(maps.Keys(mutated)))
	}
}

// An edit of one test's body mutates only the code that test covers
// (#298), not what the file's other tests cover: they are the same before
// and after. The exec prefix logs each mutation run's arguments.
func TestRefactorMutatesOnlyWhatTheChangedTestCovers(t *testing.T) {
	t.Parallel()
	test := func(msg string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"" + msg + "\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n",
		"calc_test.go": test("want 5"),
	})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}

	stdout, code := todd(t, dir, test("want five"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if runs := string(b); !strings.Contains(runs, "--match=^(Add)$") {
		t.Errorf("mutation runs %q: want only Add mutated", runs)
	}
}

// The deny names at most ten surviving mutants and counts the rest (#7).
func TestOverImplementedListsAtMostTenSurvivors(t *testing.T) {
	t.Parallel()
	stub := "package calc\n\nfunc Add(a, b int) int { return 0 }\n"
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	impl := "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n" + strings.Repeat("\thits++\n", 12) + "\treturn a + b\n}\n"
	dir := fixture(t, map[string]string{"calc.go": stub, "calc_test.go": test})

	stdout, code := todd(t, dir, impl, nil, "check", dir, "calc.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Cause != "over-implemented" {
		t.Fatalf("got %s %q, want over-implemented", got.Verdict, got.Cause)
	}
	if n := strings.Count(got.Reason, "calc.go:"); n != 10 {
		t.Errorf("reason names %d mutants, want 10: %q", n, got.Reason)
	}
	if !strings.Contains(got.Reason, " more") {
		t.Errorf("reason does not count the rest: %q", got.Reason)
	}
}

// A survivor's second pass against the whole test run (#118) that cannot
// run is a todd error, never an allow: the runs before it worked, so this
// should not happen.
func TestOverImplementedSecondPassFails(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// Breaks a test run only when the copy holds mutago's mutant 0 + a,
	// which only the second pass writes into it.
	breaker := "if grep -q '0 + a' cmd/neg/main.go; then exit 1; fi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "breaker.sh": breaker})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breaker.sh"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Fatalf("got %s %q, want deny \"todd-error\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "should not happen") {
		t.Errorf("reason %q should say the second pass failing should not happen", got.Reason)
	}
}

// The coverage map that picks a survivor's tests (#118) cannot be built:
// todd says so instead of judging the survivors without it.
func TestOverImplementedCoverageMapFails(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// Fails only the run that builds the coverage map.
	breaker := "if [ -d .todd-units ]; then echo map broken >&2; exit 1; fi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "breaker.sh": breaker})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breaker.sh"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Fatalf("got %s %q, want deny \"todd-error\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "map broken") {
		t.Errorf("reason %q should carry the map run's error", got.Reason)
	}
}

// A survivor's second pass runs only the data sets (direct subtests) that
// ran its line, not the whole test (#156).
func TestOverImplementedSecondPassRunsCoveringDataSetsOnly(t *testing.T) {
	t.Parallel()
	stub := "package calc\n\nfunc Add(a, b int) int { return 0 }\n\nfunc Sub(a, b int) int { return a - b }\n"
	impl := "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n\thits++\n\treturn a + b\n}\n\nfunc Sub(a, b int) int { return a - b }\n"
	test := `package calc

import (
	"os"
	"testing"
)

// mark logs the data set's name when the copy holds a mutant.
func mark(t *testing.T) {
	if os.Getenv("MUTANT_RUN") == "" {
		return
	}
	f, err := os.OpenFile(os.Getenv("MARKS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(t.Name() + "\n"); err != nil {
		t.Fatal(err)
	}
}

func TestCalc(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		mark(t)
		if Add(2, 3) != 5 {
			t.Fatal("want 5")
		}
	})
	t.Run("sub", func(t *testing.T) {
		mark(t)
		if Sub(3, 2) != 1 {
			t.Fatal("want 1")
		}
	})
}
`
	dir := fixture(t, map[string]string{"calc.go": stub, "calc_test.go": test})
	marks := filepath.Join(t.TempDir(), "marks")
	// A mutant of hits++ is in the copy only during the second pass.
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'var hits' calc.go && ! grep -q 'hits++' calc.go; then export MUTANT_RUN=1; fi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "MARKS=" + marks}

	stdout, code := todd(t, dir, impl, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Cause != "over-implemented" {
		t.Fatalf("got %s %q (reason %q), want over-implemented", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(marks)
	if err != nil {
		t.Fatal(err)
	}
	ran := slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b)))))
	if !slices.Equal(ran, []string{"TestCalc/add"}) {
		t.Errorf("second pass ran %v, want only TestCalc/add (only it runs Add)", ran)
	}
}

// A survivor's second pass first runs the unit that detected it in the last
// check, alone (#230, Q68): when it detects the mutant again, no other
// covering unit runs; when it does not, the others run. TestA runs Add but
// detects nothing; TestB, second in the map's order, detects the mutants.
// Each logs its name when the copy holds a mutant. The plan and the store
// are unit-tested (covcache TestPlanFor, TestFirstFailed, TestSaveLoadKillers,
// TestLoadKillersCorrupt); this is their wiring.
func TestOverImplementedSecondPassRunsLastDetectingUnitFirst(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // its own killers store
	marked := func(pkg, test, body string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + test + "(t *testing.T) {\n\tif os.Getenv(\"MUTANT_RUN\") != \"\" {\n\t\tf, err := os.OpenFile(os.Getenv(\"MARKS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\t\tif err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tdefer f.Close()\n\t\tif _, err := f.WriteString(t.Name() + \"\\n\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n" + body + "}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAddRuns(t *testing.T) { _ = Add(2, 3) }\n",
		"a/a_test.go":  marked("a", "TestA", "\t_ = calc.Add(2, 3)\n"),
		"b/b_test.go":  marked("b", "TestB", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"),
	})
	impl := "package calc\n\n// Add is the sum.\nfunc Add(a, b int) int { return a + b }\n"
	marks := filepath.Join(t.TempDir(), "marks")
	// A mutant of Add is in the copy only while mutants run.
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'Add is the sum' calc.go && ! grep -q 'return a + b' calc.go; then export MUTANT_RUN=1; fi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "MARKS=" + marks}
	ran := func() []string {
		t.Helper()
		b, err := os.ReadFile(marks)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(marks); err != nil {
			t.Fatal(err)
		}
		return slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b)))))
	}
	verdict := func(content string) string {
		t.Helper()
		// An empty outcome store each time: stored runs would hide the second pass (#349).
		stdout, code := todd(t, dir, content, append(env, "TODD_CACHE="+t.TempDir()), "check", dir, "calc.go")
		var got struct{ Verdict, Cause, Reason string }
		if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
			t.Fatalf("exit %d, stdout %q", code, stdout)
		}
		return got.Verdict + " " + got.Cause
	}

	first := verdict(impl)
	if got := ran(); !slices.Equal(got, []string{"TestA", "TestB"}) {
		t.Fatalf("first check: second pass ran %v, want TestA and TestB", got)
	}
	second := verdict(impl)

	if second != first {
		t.Errorf("second check %q, want the first's %q", second, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestB"}) {
		t.Errorf("second check: second pass ran %v, want only TestB, the last to detect the mutants", got)
	}

	// TestB stops detecting the mutants and TestA starts: the hint costs
	// one run, then the others run.
	write(t, filepath.Join(dir, "a/a_test.go"), marked("a", "TestA", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"))
	write(t, filepath.Join(dir, "b/b_test.go"), marked("b", "TestB", "\t_ = calc.Add(2, 3)\n"))
	if got := verdict(impl); got != first {
		t.Errorf("check with a wrong hint %q, want %q", got, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestA", "TestB"}) {
		t.Errorf("check with a wrong hint: second pass ran %v, want TestB (the hint), then TestA", got)
	}
}

// The coverage map is cached (#145): a later check re-runs only the tests
// that ran a function whose body changed since the map was built.
func TestCoverageMapRerunsOnlyTestsOfChangedFuncs(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return `package calc

import (
	"os"
	"testing"
)

func ` + name + `(t *testing.T) {
	if os.Getenv("GOCOVERDIR") != "" { // a map build
		f, err := os.OpenFile(os.Getenv("MARKS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(t.Name() + "\n"); err != nil {
			t.Fatal(err)
		}
	}
	if ` + call + ` != ` + want + ` {
		t.Fatal("want ` + want + `")
	}
}
`
	}
	calc := func(add, sub string) string {
		return "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	// One file: the cache must tell its functions apart.
	add := calc("\thits++\n\treturn a + b\n", "\treturn a - b\n")
	other := func(src string) string { return strings.Replace(src, "package calc", "package other", 1) }
	dir := fixture(t, map[string]string{
		"calc.go":             calc("\treturn 0\n", "\treturn a - b\n"),
		"add_test.go":         test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go":         test("TestSub", "Sub(3, 2)", "1"),
		"other/other.go":      "package other\n\nfunc One() int { return 1 }\n",
		"other/other_test.go": other(test("TestOne", "One()", "1")),
	})
	marks := filepath.Join(t.TempDir(), "marks")
	env := []string{"TODD_TEST_TIMEOUT=60s", "MARKS=" + marks, "XDG_CACHE_HOME=" + t.TempDir()}
	built := func() []string {
		t.Helper()
		b, err := os.ReadFile(marks)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(marks); err != nil {
			t.Fatal(err)
		}
		return slices.Sorted(slices.Values(strings.Fields(string(b))))
	}

	// Each check has a survivor (hits++), so each needs the map.
	if stdout, code := todd(t, dir, add, env, "check", dir, "calc.go"); code != 0 || !strings.Contains(stdout, "over-implemented") {
		t.Fatalf("check 1: exit %d, stdout %q", code, stdout)
	}
	if got := built(); !slices.Equal(got, []string{"TestAdd", "TestAdd", "TestOne", "TestSub"}) {
		t.Fatalf("check 1 maps ran %v, want all tests (the clean tree's map, #193), then TestAdd again (Add changed)", got)
	}
	write(t, filepath.Join(dir, "calc.go"), add)
	// A new test file: its package re-runs whole, the new test included.
	write(t, filepath.Join(dir, "other", "two_test.go"), other(test("TestTwo", "One()+One()", "2")))
	sub := calc("\thits++\n\treturn a + b\n", "\thits++\n\treturn a - b\n")
	if stdout, code := todd(t, dir, sub, env, "check", dir, "calc.go"); code != 0 || !strings.Contains(stdout, "untested-change") {
		t.Fatalf("check 2: exit %d, stdout %q", code, stdout)
	}

	if got := built(); !slices.Equal(got, []string{"TestOne", "TestSub", "TestTwo"}) {
		t.Errorf("check 2 map ran %v, want TestSub (Sub's body changed) and package other's tests (a test file came)", got)
	}
}

// The affected tests are those of the changes since HEAD (ADR 0007, #194),
// not since the latest cached map: check 1's second pass maps its own tree
// (Add changed), yet check 2 runs TestAdd again with TestSub. Check 2 ends
// red, so no mutation runs: every mark comes from a selected run.
func TestProdChangeRunsTestsOfChangesSinceHead(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif testing.CoverMode() == \"\" {\n\t\tf, err := os.OpenFile(os.Getenv(\"MARKS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\t\tif err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tdefer f.Close()\n\t\tif _, err := f.WriteString(t.Name() + \"\\n\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	calc := func(add, sub string) string {
		return "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":     calc("\treturn a + b\n", "\treturn a - b\n"),
		"add_test.go": test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go": test("TestSub", "Sub(3, 2)", "1"),
	})
	marks := filepath.Join(t.TempDir(), "marks")
	env := []string{"TODD_TEST_TIMEOUT=60s", "MARKS=" + marks, "XDG_CACHE_HOME=" + t.TempDir()}
	add := calc("\thits++\n\treturn a + b\n", "\treturn a - b\n")
	if stdout, code := todd(t, dir, add, env, "check", dir, "calc.go"); code != 0 || !strings.Contains(stdout, "untested-change") {
		t.Fatalf("check 1: exit %d, stdout %q", code, stdout)
	}
	write(t, filepath.Join(dir, "calc.go"), add)
	if err := os.Remove(marks); err != nil {
		t.Fatal(err)
	}

	stdout, code := todd(t, dir, calc("\thits++\n\treturn a + b\n", "\treturn a + b\n"), env, "check", dir, "calc.go")

	if code != 0 || strings.Contains(stdout, "todd-error") {
		t.Fatalf("check 2: exit %d, stdout %q", code, stdout)
	}
	b, err := os.ReadFile(marks)
	if err != nil {
		t.Fatal(err)
	}
	if ran := slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b))))); !slices.Equal(ran, []string{"TestAdd", "TestSub"}) {
		t.Errorf("check 2 ran %v, want TestAdd and TestSub (Add and Sub changed since HEAD)", ran)
	}
}

// The survivors' second passes (#118) run in parallel: each run of a mutant
// waits until two have started, which one-by-one runs never reach.
func TestOverImplementedSecondPassInParallel(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// A run of one of mutago's mutants of 0 - a (only the second pass writes
	// them into the copy) registers in $BARRIER and waits up to 20s for a
	// second one, else it fails.
	barrier := "if grep -qE 'return (0 \\+ a|1 - a|-1 - a) }' cmd/neg/main.go; then\n" +
		"\ttouch \"$BARRIER/$$\"\n\ti=0\n" +
		"\twhile [ \"$(ls \"$BARRIER\" | wc -l)\" -lt 2 ]; do\n" +
		"\t\ti=$((i + 1)); [ $i -gt 200 ] && exit 1\n\t\tsleep 0.1\n\tdone\nfi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "barrier.sh": barrier})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./barrier.sh", "BARRIER=" + t.TempDir()}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q, want allow \"red\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
}

// With one slot (GOMAXPROCS=1) the three survivors' second passes (#118)
// run one after another, so each run must free its slot.
func TestOverImplementedSecondPassFreesSlots(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test})
	env := []string{"TODD_TEST_TIMEOUT=60s", "GOMAXPROCS=1"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q, want allow \"red\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
}

// A mutant whose diff does not fit the code (#118) is a todd error, never
// skipped: here the hunk headers in mutago's report point past the file.
func TestOverImplementedMutantDiffDoesNotApply(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// Runs the command, then moves every hunk of the report's diffs past
	// the end of the file.
	breakDiffs := "\"$@\"; rc=$?\nif [ -f report.json ]; then sed -i 's/@@ -[0-9]*/@@ -999/g' report.json; fi\nexit $rc\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "breakdiffs.sh": breakDiffs})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breakdiffs.sh"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Fatalf("got %s %q, want deny \"todd-error\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "could not apply the mutant") {
		t.Errorf("reason %q should say the mutant could not be applied", got.Reason)
	}
}

// Q71's after-run meets a mutant with the touched tests first (#334): they
// caught it before. TestOther, in another package, runs Add too; it leaves
// a marker file when it runs outside the coverage runs.
func TestRedTestEditMeetsTouchedTestsFirst(t *testing.T) {
	t.Parallel()
	add := func(msg string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"" + msg + "\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        add("want 5"),
		"sub.go":              "package calc\n\nfunc Sub(a, b int) int { return 0 }\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() == \"\" {\n\t\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	write(t, filepath.Join(dir, "sub_test.go"), "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n") // red, not committed
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, add("Add(2, 3) should be 5"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow \"red\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want the touched TestAdd to catch every mutant first")
	}
}

// A Q71 mutant run that hangs (here: Count without c++ never ends) stops at
// a timeout from the unmutated run of the same tests, not at the test
// timeout (#335), and counts as caught.
func TestRedTestEditTimesMutantsOnTheirTests(t *testing.T) {
	t.Parallel()
	count := func(msg string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) {\n\tif Count(3) != 3 {\n\t\tt.Fatal(\"" + msg + "\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"count.go":      "package calc\n\nfunc Count(n int) int {\n\tc := 0\n\tfor c < n {\n\t\tc++\n\t}\n\treturn c\n}\n",
		"count_test.go": count("want 3"),
		"sub.go":        "package calc\n\nfunc Sub(a, b int) int { return 0 }\n",
	})
	write(t, filepath.Join(dir, "sub_test.go"), "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n") // red, not committed
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")

	stdout, code := todd(t, dir, count("Count(3) should be 3"), []string{"TODD_TEST_TIMEOUT=3m", "TODD_METRICS=" + metrics}, "check", dir, "count_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow \"red\"", got.Verdict, got.Cause, got.Reason)
	}
	for _, r := range toolRuns(t, metrics) {
		if r.Ms > 90_000 {
			t.Errorf("a tool run took %d ms, want the hanging mutant stopped well before the 3m test timeout", r.Ms)
		}
	}
}

// markedAdd is a test of Add that fails with msg and, first, appends a line
// to $MARKS when Add is wrong: only a mutant makes it wrong.
func markedAdd(msg string) string {
	return `package calc

import (
	"os"
	"testing"
)

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		f, err := os.OpenFile(os.Getenv("MARKS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = f.WriteString("mutant\n")
			_ = f.Close()
		}
		t.Fatal("` + msg + `")
	}
}
`
}

// marks counts the lines in the file at path; none if it is missing.
func marks(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}

// The same test edit on red checked twice (#348): the second check reuses
// each stored Q71 mutant run (before and after the edit), so no mutant
// runs, and gives the same verdict. TestSub keeps the tree red.
func TestTestEditTwiceReusesMutantRuns(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": markedAdd("want 5"),
		"sub.go":       "package calc\n\nfunc Sub(a, b int) int { return 0 }\n",
	})
	write(t, filepath.Join(dir, "sub_test.go"), "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n") // red, not committed
	path := filepath.Join(t.TempDir(), "marks")
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + t.TempDir(), "MARKS=" + path}
	edit := markedAdd("Add(2, 3) should be 5")

	first, _ := todd(t, dir, edit, env, "check", dir, "calc_test.go")
	var got struct{ Verdict, Cause string }
	if err := json.Unmarshal([]byte(first), &got); err != nil || got.Verdict != "allow" || got.Cause != "red" {
		t.Fatalf("first check %s, want allow red (%v)", first, err)
	}
	ran := marks(t, path)
	if err := os.Remove(path); err != nil {
		t.Fatalf("first check: no mutant ran (%v)", err)
	}
	second, _ := todd(t, dir, edit, env, "check", dir, "calc_test.go")

	if second != first {
		t.Errorf("second check %s, want the first's %s", second, first)
	}
	if n := marks(t, path); n != 0 {
		t.Errorf("second check: %d mutant runs (first: %d), want none", n, ran)
	}
}

// A checkpoint gives the exec prefix the project root as TODD_ROOT, e.g. to
// mount vendor/ (#287): only the root, not the shadow copy, has .git.
func TestCheckTreeGivesPrefixTheRoot(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})

	got := check.CheckTree(golang.Go{}, check.ConfigFrom(append(corpusEnv, `TODD_EXEC=test -d "$TODD_ROOT/.git" &&`)), dir, "HEAD")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}

// So does a check of one edit, the hook's (#287).
func TestCheckGivesPrefixTheRoot(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})

	stdout, _ := todd(t, dir, strings.Replace(prodAdd, "a + b", "b + a", 1), []string{"TODD_TEST_TIMEOUT=60s", `TODD_EXEC=test -d "$TODD_ROOT/.git" &&`}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
}

// A PHP checkpoint on a tree whose composer.lock differs from the base is
// skipped, before any tool runs: the mounted vendor/ may not match it (#287).
func TestPHPCheckpointSkipsChangedLock(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t, map[string]string{"composer.json": "{}\n", "composer.lock": "{}\n", "src/Calc.php": "<?php\n"})
	write(t, filepath.Join(dir, "composer.lock"), "{\"packages\": []}\n")

	got := check.CheckTree(php.New(dir), check.ConfigFrom(append(corpusEnv, "TODD_EXEC=false")), dir, "HEAD")

	if got.Verdict != "allow" || got.Cause != "skipped" || !strings.Contains(got.Reason, "composer.lock") {
		t.Errorf("got %s %q (%s), want allow skipped naming composer.lock", got.Verdict, got.Cause, got.Reason)
	}
}

// A PHP checkpoint runs its tests without vendor/ in the shadow copy: the
// exec prefix mounts it (#287). This prefix reports green only when vendor/
// is not there, and otherwise runs Codeception, which is not there either.
func TestPHPShadowCopyLeavesOutVendor(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t, map[string]string{"composer.json": "{}\n", ".gitignore": "vendor/\n", "src/Calc.php": "<?php\n"})
	write(t, filepath.Join(dir, "vendor", "autoload.php"), "<?php\n")
	prefix := `TODD_EXEC=[ ! -e vendor ] && echo '<testsuites><testsuite tests="1"/></testsuites>' && exit 0;`

	got := check.CheckTree(php.New(dir), check.ConfigFrom(append(corpusEnv, prefix)), dir, "HEAD")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}

// The same production edit to green checked twice (#350): the second
// check takes each mutation-tool call's stored report, so the tool does
// not run, and gives the same verdict.
func TestProdEditTwiceReusesMutationReports(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 7 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
	})
	path := filepath.Join(t.TempDir(), "marks")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo >> \""+path+"\" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir()}
	green := "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n"

	first, _ := todd(t, dir, green, env, "check", dir, "calc.go")
	ran := marks(t, path)
	if ran == 0 {
		t.Fatalf("first check %s: no mutation-tool run", first)
	}
	second, _ := todd(t, dir, green, env, "check", dir, "calc.go")

	if second != first {
		t.Errorf("second check %s, want the first's %s", second, first)
	}
	if n := marks(t, path) - ran; n != 0 {
		t.Errorf("second check: %d mutation-tool runs (first: %d), want none", n, ran)
	}
}

// A mutation-tool call that failed, timed out or left a report todd can't
// read is not stored (#350): the next check runs it again and judges the
// edit.
func TestMutationToolCallNotStoredUnlessItEnds(t *testing.T) {
	t.Parallel()
	for name, first := range map[string]struct{ do, limit string }{
		"failed":            {"exit 1", "60s"},
		"timed out":         {"exec sleep 60", "3s"},
		"report unreadable": {"echo broken > report.json; exit 0", "60s"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := fixture(t, map[string]string{
				"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 7 }\n",
				"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
			})
			state := t.TempDir()
			path := filepath.Join(state, "marks")
			prefix := filepath.Join(state, "prefix.sh")
			write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo >> \""+path+"\"\n  if [ ! -e \""+state+"/once\" ]; then touch \""+state+"/once\"; "+first.do+"; fi ;;\nesac\nexec \"$@\"\n")
			if err := os.Chmod(prefix, 0o755); err != nil {
				t.Fatal(err)
			}
			cache := "TODD_CACHE=" + t.TempDir()
			green := "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n"
			todd(t, dir, green, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=" + first.limit, "TODD_EXEC=" + prefix, cache}, "check", dir, "calc.go")

			stdout, _ := todd(t, dir, green, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_EXEC=" + prefix, cache}, "check", dir, "calc.go")

			var got struct{ Verdict, Cause string }
			if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" || marks(t, path) != 2 {
				t.Errorf("second check %s after %d mutation-tool runs, want allow after 2 (%v)", stdout, marks(t, path), err)
			}
		})
	}
}

// The same production edit to green checked twice (#349): the second check
// takes each pass-2 run from the store, logs it as a stored run, and gives
// the same verdict. Check 1 runs TestA and TestB together; check 2 plans
// TestB, the last to detect, alone, and takes check 1's run of both. A check
// with an empty store then runs only TestB: the stored run kept it as the
// killer (Q68).
func TestProdEditTwiceReusesPass2Runs(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // its own killers store
	marked := func(pkg, test, body string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + test + "(t *testing.T) {\n\tif os.Getenv(\"MUTANT_RUN\") != \"\" {\n\t\tf, err := os.OpenFile(os.Getenv(\"MARKS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\t\tif err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tdefer f.Close()\n\t\tif _, err := f.WriteString(t.Name() + \"\\n\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n" + body + "}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAddRuns(t *testing.T) { _ = Add(2, 3) }\n",
		"a/a_test.go":  marked("a", "TestA", "\t_ = calc.Add(2, 3)\n"),
		"b/b_test.go":  marked("b", "TestB", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"),
	})
	impl := "package calc\n\n// Add is the sum.\nfunc Add(a, b int) int { return a + b }\n"
	marks := filepath.Join(t.TempDir(), "marks")
	// A mutant of Add is in the copy only while mutants run.
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'Add is the sum' calc.go && ! grep -q 'return a + b' calc.go; then export MUTANT_RUN=1; fi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	metrics := filepath.Join(t.TempDir(), "metrics")
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "MARKS=" + marks}
	ran := func() []string {
		t.Helper()
		b, err := os.ReadFile(marks)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		_ = os.Remove(marks)
		return slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b)))))
	}
	cache := "TODD_CACHE=" + t.TempDir()

	first, _ := todd(t, dir, impl, append(env, cache), "check", dir, "calc.go")
	if got := ran(); !slices.Equal(got, []string{"TestA", "TestB"}) {
		t.Fatalf("first check %s: second pass ran %v, want TestA and TestB", first, got)
	}
	second, _ := todd(t, dir, impl, append(env, cache, "TODD_METRICS="+metrics), "check", dir, "calc.go")

	if second != first {
		t.Errorf("second check %s, want the first's %s", second, first)
	}
	if got := ran(); len(got) != 0 {
		t.Errorf("second check: second pass ran %v, want none", got)
	}
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	stored := 0
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var rec struct{ Msg string }
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("metrics line %q: %v", line, err)
		}
		if rec.Msg == "stored run" {
			stored++
		}
	}
	if stored == 0 {
		t.Error("second check logged no stored run")
	}
	empty := "TODD_CACHE=" + t.TempDir()
	todd(t, dir, impl, append(env, empty), "check", dir, "calc.go")
	if got := ran(); !slices.Equal(got, []string{"TestB"}) {
		t.Errorf("check with an empty store: second pass ran %v, want only TestB, kept as the killer by the stored run", got)
	}
	todd(t, dir, impl, append(env, empty), "check", dir, "calc.go")
	if got := ran(); len(got) != 0 {
		t.Errorf("check after it: second pass ran %v, want none (TestB's run alone is stored)", got)
	}
}

// A pass-2 run that timed out is not stored (#349, Q74): the next check runs
// it again. The first mutant run hangs past the test timeout.
func TestPass2RunTimedOutRunsAgain(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // its own killers store
	marked := func(pkg, test, body string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + test + "(t *testing.T) {\n\tif os.Getenv(\"MUTANT_RUN\") != \"\" {\n\t\tf, err := os.OpenFile(os.Getenv(\"MARKS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\t\tif err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tdefer f.Close()\n\t\tif _, err := f.WriteString(t.Name() + \"\\n\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n" + body + "}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAddRuns(t *testing.T) { _ = Add(2, 3) }\n",
		"a/a_test.go":  marked("a", "TestA", "\t_ = calc.Add(2, 3)\n"),
		"b/b_test.go":  marked("b", "TestB", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"),
	})
	impl := "package calc\n\n// Add is the sum.\nfunc Add(a, b int) int { return a + b }\n"
	state := t.TempDir()
	path := filepath.Join(state, "marks")
	// A mutant of Add is in the copy only while mutants run; the first such
	// run hangs.
	prefix := filepath.Join(state, "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'Add is the sum' calc.go && ! grep -q 'return a + b' calc.go; then\n  export MUTANT_RUN=1\n  if mkdir \""+state+"/once\" 2>/dev/null; then sleep 60; fi\nfi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=15s", "TODD_EXEC=" + prefix, "MARKS=" + path, "TODD_CACHE=" + t.TempDir()}

	first, _ := todd(t, dir, impl, env, "check", dir, "calc.go")
	if _, err := os.Stat(filepath.Join(state, "once")); err != nil {
		t.Fatalf("first check %s: no mutant run hung (%v)", first, err)
	}
	_ = os.Remove(path)
	second, _ := todd(t, dir, impl, env, "check", dir, "calc.go")

	if second != first {
		t.Errorf("second check %s, want the first's %s", second, first)
	}
	if n := marks(t, path); n == 0 {
		t.Error("second check: no pass-2 run, want the one that timed out again")
	}
}

// A pass-2 run whose mutant hangs stops at twice the unmutated run of its
// tests plus 10 s (#390), as Q71's runs do, not at the test timeout, and
// counts as detected. Every pass-2 mutant run hangs here.
func TestPass2HangingMutantStopsAtItsTestsTime(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // its own killers store
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAddRuns(t *testing.T) { _ = Add(2, 3) }\n",
		"b/b_test.go":  "package b\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestB(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	impl := "package calc\n\n// Add is the sum.\nfunc Add(a, b int) int { return a + b }\n"
	// A mutant of Add is in the copy only while pass-2 mutants run.
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'Add is the sum' calc.go && ! grep -q 'return a + b' calc.go; then\n  sleep 600\nfi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	env := []string{"TODD_TEST_TIMEOUT=3m", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir(), "TODD_METRICS=" + metrics}

	stdout, code := todd(t, dir, impl, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow: a hanging mutant counts as detected", got.Verdict, got.Cause, got.Reason)
	}
	for _, r := range toolRuns(t, metrics) {
		if r.Ms > 90_000 {
			t.Errorf("a tool run took %d ms, want the hanging mutants stopped well before the 3m test timeout", r.Ms)
		}
	}
}
