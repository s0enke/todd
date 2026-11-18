package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Plumbing tests run `todd check` in-process (#174, Q65) on a temp git repo
// with a Go fixture project and the real tools: runs, processes, timeouts,
// TODD_EXEC, test selection, mutation passes. Which verdict a change gets is
// the corpus's job (corpus_test.go); the helpers are in e2e_test.go.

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

// marks counts the lines in the file at path; none if it is missing.
func marks(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}
