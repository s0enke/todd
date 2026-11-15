package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Two cuts in a row of a test-only package, on the same production code
// (#657, Q94): the second takes pass one from the detection map the first
// filled, so it calls mutago not once. Both cuts' tests ran only Add, so
// the second mutates no function the first did not. The exec prefix logs
// each mutation run.
func TestSecondCutCallsNoMutago(t *testing.T) {
	t.Parallel()
	e2e := func(want string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"" + want + "\")\n\t}\n}\n"
	}
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture(t, map[string]string{
		"calc.go":         prodAdd,
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"e2e/add_test.go": e2e("want 5"),
	})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir()}
	check := func(content string) {
		t.Helper()
		stdout, _ := todd(t, dir, content, env, "check", dir, "e2e/add_test.go")
		var got struct{ Verdict, Cause, Reason string }
		if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" || got.Cause != "refactor" {
			t.Fatalf("stdout %q (%v), want allow refactor", stdout, err)
		}
	}
	check(e2e("Add(2, 3) should be 5"))
	first := marks(t, log)
	write(t, filepath.Join(dir, "e2e/add_test.go"), e2e("Add(2, 3) should be 5"))

	check(e2e("Add(2, 3) must be 5"))

	if n := marks(t, log) - first; first == 0 || n != 0 {
		t.Errorf("mutation runs: first cut %d, second %d; want some, then none", first, n)
	}
}
