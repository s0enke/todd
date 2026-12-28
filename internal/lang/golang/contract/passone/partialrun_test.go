package passone

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A test is added to a function with one mutant that no test catches (#2135):
// the helper gets that mutant and the new test only. The mutants of the
// return line keep the answer that TestAdd caught them. An added test is
// judged on the tree before it, so the check of the test after it is the
// first one whose mutants run against it.
func TestAnAddedTestRunsOnlyTheMutantThatNoTestCaught(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "plans")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*.todd-passone/main.go*) { cat .todd-passone/plan.json; echo; } >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nvar last int\n\nfunc Add(a, b int) int {\n\tlast = a\n\treturn a + b\n}\n",
		"calc/calc_test.go": caughtByTests(pinsAdd, "sum"),
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	// plans are the runs of the helper so far: the -run patterns of each mutant.
	plans := func() (runs [][][]string) {
		b, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(b)) {
			var plan []struct{ Runs []string }
			if err := json.Unmarshal([]byte(line), &plan); err != nil {
				t.Fatal(err)
			}
			run := [][]string{}
			for _, m := range plan {
				run = append(run, m.Runs)
			}
			runs = append(runs, run)
		}
		return runs
	}
	first := caughtByTests(pinsAdd, "sum") + addTest("TestLast", "Add(7, 1) != 8 || last != 7")
	if got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", first); got.Verdict != "allow" || got.Cause != "test-added" {
		t.Fatalf("TestLast added: got %+v, want allow test-added", got)
	}
	fixture.WriteFile(t, filepath.Join(dir, "calc/calc_test.go"), first)
	before := plans()

	got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", first+addTest("TestMore", "Add(1, 1) != 2"))

	if len(before) != 1 || len(before[0]) < 2 {
		t.Fatalf("the helper runs of the first check %q, want one of some mutants", before)
	}
	after := plans()[len(before):]
	if got.Verdict != "allow" || len(after) != 1 || len(after[0]) != 1 || !slices.Equal(after[0][0], []string{"^(TestLast)$"}) {
		t.Errorf("got %+v, helper runs %q; want allow, and one run of one mutant against TestLast", got, after)
	}
}
