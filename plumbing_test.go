package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
)

// Plumbing tests run `todd check` in-process (#174, Q65) on a temp git repo
// with a Go fixture project and the real tools: runs, processes, timeouts,
// TODD_EXEC, test selection, mutation passes. Which verdict a change gets is
// the corpus's job (corpus_test.go); the helpers are in e2e_test.go.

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

// A production edit's mutants on the changed lines run only the tests that
// ran their code, per the coverage map after the edit (#496): TestSub, not
// TestAdd, under todd's limit, in diff mode. The exec prefix logs each
// mutation run's arguments.
func TestOverImplementedMutantsRunOnlyTheTestsThatRanTheirCode(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 7 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
	})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	green := "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n"

	stdout, code := todd(t, dir, green, []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" {
		t.Fatalf("exit %d, stdout %q (%v), want allow", code, stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	runs := string(b) // each run's script spans lines: count its flags
	if n := strings.Count(runs, "--config="); n == 0 || strings.Count(runs, "--git-diff-lines") != n || strings.Count(runs, "--test-flags=-run=^(TestSub)$") != n || strings.Count(runs, "--exec-timeout=") != n {
		t.Errorf("mutation runs %q: want each in diff mode with -run=^(TestSub)$ and todd's --exec-timeout", runs)
	}
}

// A test edit in a package without production code mutates only the code
// under inspection (#493): the lines its tests ran, not their whole
// function. TestAbs never runs Abs's negative branch, so that branch's
// mutant 0 + a never meets TestAbsNeg, which runs it; the comparison's
// mutant a <= 0 does. The exec prefix logs each test run's mutant.
func TestTestOnlyRefactorMutatesOnlyTheLinesItsTestsRan(t *testing.T) {
	t.Parallel()
	e2e := func(name, call, want string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Abs(" + call + ") != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	log := filepath.Join(t.TempDir(), "mutants.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) ;;\n*) grep -q '0 + a' calc.go 2>/dev/null && echo uncovered >> "+log+"\ngrep -q 'a <= 0' calc.go 2>/dev/null && echo covered >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture(t, map[string]string{
		"calc.go":         "package calc\n\nfunc Abs(a int) int {\n\tif a < 0 {\n\t\ta = 0 - a\n\t}\n\treturn a\n}\n",
		"e2e/abs_test.go": e2e("TestAbs", "2", "2"),
		"e2e/neg_test.go": e2e("TestAbsNeg", "-2", "2"),
	})

	stdout, _ := todd(t, dir, e2e("TestAbsFromOutside", "2", "2"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "e2e/abs_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("stdout %q (%v), want allow refactor", stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if runs := string(b); !strings.Contains(runs, "covered") || strings.Contains(runs, "uncovered") {
		t.Errorf("mutant runs %q: want a <= 0 run, never 0 + a", runs)
	}
}

// A test refactor's mutants run only the tests that ran the mutated code,
// per the coverage map (#497): TestAdd and TestAddAgain, not TestSub. The
// per-mutant limit is todd's own, from the map's times, not mutago's
// derived from the selected tests' shorter run. The exec prefix logs each
// mutation run's arguments.
func TestRefactorMutantsRunOnlyTheTestsThatRanTheirCode(t *testing.T) {
	t.Parallel()
	test := func(msg string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"" + msg + "\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n",
		"calc_test.go": test("want 5"),
		"add_test.go":  "package calc\n\nimport \"testing\"\n\nfunc TestAddAgain(t *testing.T) {\n\tif Add(1, 1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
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
	runs := string(b) // each run's script spans lines: count its flags
	if n := strings.Count(runs, "--config="); n == 0 || strings.Count(runs, "--test-flags=-run=^(TestAdd|TestAddAgain)$") != n || strings.Count(runs, "--exec-timeout=") != n || strings.Contains(runs, "--timeout-coefficient") {
		t.Errorf("mutation runs %q: want each with -run=^(TestAdd|TestAddAgain)$ and todd's --exec-timeout", runs)
	}
}

// A test edit that drops a check lets mutants of Add escape, so they run
// again on the tree before the edit (#497): there too only TestAdd, the one
// test that ran Add, not TestSub. The exec prefix logs each mutation run's
// arguments.
func TestWeakenedTestsMutantsRunOnlyTheTestsThatRanTheirCode(t *testing.T) {
	t.Parallel()
	sub := "\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}" + sub,
	})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	weakened := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}" + sub

	stdout, code := todd(t, dir, weakened, []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Fatalf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	runs := string(b) // each run's script spans lines: count its flags
	if n := strings.Count(runs, "--config="); n != 2 || strings.Count(runs, "--test-flags=-run=^(TestAdd)$") != n || strings.Contains(runs, "--timeout-coefficient") {
		t.Errorf("mutation runs %q: want two, each with -run=^(TestAdd)$ and todd's --exec-timeout", runs)
	}
}

// An edit that only adds a test looks for mutants no test detected before
// with only the tests that ran their code (#497): TestAdd and the added
// TestAddAgain, not TestSub, under todd's limit. mutago's own limit counts a
// mutant that times out as detected, and the added test's kill of it is
// lost. The exec prefix logs each mutation run's arguments.
func TestAddedTestsMutantsRunOnlyTheTestsThatRanTheirCode(t *testing.T) {
	t.Parallel()
	add := "\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	sub := "\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"" + add + sub,
	})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	again := "\nfunc TestAddAgain(t *testing.T) {\n\tif Add(1, 1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"

	stdout, code := todd(t, dir, "package calc\n\nimport \"testing\""+add+sub+again, []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" {
		t.Fatalf("exit %d, stdout %q (%v), want allow", code, stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	runs := string(b) // each run's script spans lines: count its flags
	if n := strings.Count(runs, "--config="); n == 0 || strings.Count(runs, "--test-flags=-run=^(TestAdd|TestAddAgain)$") != n || strings.Count(runs, "--exec-timeout=") != n {
		t.Errorf("mutation runs %q: want each with -run=^(TestAdd|TestAddAgain)$ and todd's --exec-timeout", runs)
	}
}

// A test refactor in a package without production code mutates the code
// its tests ran in another package with only that package's tests that ran
// it (#497): calc's TestAdd, not TestSub, under todd's limit. The edited
// e2e test is not one of calc's tests. The exec prefix logs each mutation
// run's arguments.
func TestTestOnlyRefactorMutantsRunOnlyTheTestsThatRanTheirCode(t *testing.T) {
	t.Parallel()
	e2e := func(name string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":         "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
		"e2e/add_test.go": e2e("TestAdd"),
	})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}

	stdout, _ := todd(t, dir, e2e("TestAddFromOutside"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, "check", dir, "e2e/add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" {
		t.Fatalf("stdout %q (%v), want allow", stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	runs := string(b) // each run's script spans lines: count its flags
	if n := strings.Count(runs, "--config="); n == 0 || strings.Count(runs, "--test-flags=-run=^(TestAdd)$") != n || strings.Count(runs, "--exec-timeout=") != n {
		t.Errorf("mutation runs %q: want each with -run=^(TestAdd)$ and todd's --exec-timeout", runs)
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

// A program's tests run it as a child (go run), outside the import graph:
// when the program links a new package (Q66), the units that ran its code
// run again (#194). TestNegBinary leaves a marker file when it runs on
// the edited tree, the one whose program links lib.
func TestProdImportInProgramRunsTestsThatRanIt(t *testing.T) {
	t.Parallel()
	neg := func(imports string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n" + imports + ")\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(-a)\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil || string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q (%v), want -3\", out, err)\n\t}\n\tsrc, err := os.ReadFile(\"cmd/neg/main.go\")\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif !strings.Contains(string(src), \"example.com/calc/lib\") {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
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

// marks counts the lines in the file at path; none if it is missing.
func marks(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}

// The files git ignores (.env, generated code) are in the judged tree too, as
// in the project (#280): here a test reads one.
func TestCheckTreeOfKeepsIgnoredFiles(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestLimit(t *testing.T) {\n\tif b, err := os.ReadFile(\"limit.txt\"); err != nil || string(b) != \"5\" {\n\t\tt.Fatal(b, err)\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test, ".gitignore": "limit.txt\n"})
	write(t, filepath.Join(dir, "limit.txt"), "5")

	got := check.CheckTreeOf(golang.Go{}, runner.ConfigFrom(corpusEnv), dir, "HEAD", "HEAD^{tree}")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}

// A checkpoint of a tree-ish keeps the project's map of HEAD (#280): the next
// one takes it instead of building it again in its own worktree.
func TestCheckTreeOfKeepsHeadMap(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	c := runner.ConfigFrom(corpusEnv)

	check.CheckTreeOf(golang.Go{}, c, dir, "HEAD", "HEAD^{tree}")
	head, ok := covcache.LoadHead(dir)
	if !ok {
		t.Fatal("the project has no map of HEAD")
	}
	head.Deps = map[string][]string{"taken": nil} // read only on import changes
	if err := covcache.SaveHead(dir, head); err != nil {
		t.Fatal(err)
	}
	check.CheckTreeOf(golang.Go{}, c, dir, "HEAD", "HEAD^{tree}")

	again, _ := covcache.LoadHead(dir)
	if _, taken := again.Deps["taken"]; !taken {
		t.Errorf("deps %v: the map of HEAD was built again", again.Deps)
	}
}

// A tree-ish named as the project names it (#280): HEAD^ HEAD judges the last
// commit, not the edits made since. In the worktree, HEAD is the base.
func TestCheckTreeOfLastCommit(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	write(t, filepath.Join(dir, "calc_test.go"), strings.Replace(test, "!= 5", "!= 6", 1))
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "red")
	write(t, filepath.Join(dir, "calc_test.go"), test)

	got := check.CheckTreeOf(golang.Go{}, runner.ConfigFrom(corpusEnv), dir, "HEAD^", "HEAD")

	if got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got %s %q (%s), want deny red", got.Verdict, got.Cause, got.Reason)
	}
}

// A project in a subdir of its git repo reads HEAD's files from the project
// root, not the repo root: a checkpoint judges the changed lines only, not
// untested code it did not touch.
func TestCheckTreeProjectInSubdir(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	prod := prodAdd + "\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n"
	dir := gitRepo(t, map[string]string{"sub/go.mod": fixtureGoMod, "sub/calc.go": prod, "sub/calc_test.go": test})
	write(t, filepath.Join(dir, "sub", "calc.go"), strings.Replace(prod, "a + b", "b + a", 1))

	got := check.CheckTree(golang.Go{}, runner.ConfigFrom(corpusEnv), filepath.Join(dir, "sub"), "HEAD")

	if got.Verdict != "allow" {
		t.Errorf("got %s %q (%s), want allow", got.Verdict, got.Cause, got.Reason)
	}
}

// In a subdir project, changed tests run on the base's production code as
// HEAD has it there: they pass, so the change is a refactor (Q75).
func TestCheckTreeProjectInSubdirBaseGreen(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := gitRepo(t, map[string]string{"sub/go.mod": fixtureGoMod, "sub/calc.go": prodAdd, "sub/calc_test.go": test})
	write(t, filepath.Join(dir, "sub", "calc_test.go"), strings.Replace(test, "want 5", "Add(2, 3) should be 5", 1))
	write(t, filepath.Join(dir, "sub", "calc.go"), strings.Replace(prodAdd, "a + b", "b + a", 1))

	got := check.CheckTree(golang.Go{}, runner.ConfigFrom(corpusEnv), filepath.Join(dir, "sub"), "HEAD")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}

// A base or a tree git does not know is todd's error (#280).
func TestCheckTreeOfUnknownTreeish(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	for _, args := range [][2]string{{"nope", "HEAD^{tree}"}, {"HEAD", "nope"}} {
		got := check.CheckTreeOf(golang.Go{}, runner.ConfigFrom(corpusEnv), dir, args[0], args[1])

		if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "nope") {
			t.Errorf("%v: got %s %q (%s), want deny todd-error naming nope", args, got.Verdict, got.Cause, got.Reason)
		}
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

	got := check.CheckTree(php.New(dir), runner.ConfigFrom(append(corpusEnv, prefix)), dir, "HEAD")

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
