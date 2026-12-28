package passone

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// addTest is the source of a test of Add named name that fails unless cond
// is false.
func addTest(name, cond string) string {
	return "\nfunc " + name + "(t *testing.T) {\n\tif " + cond + " {\n\t\tt.Fatal(\"add\")\n\t}\n}\n"
}

// addingTests commits a module whose calc package has Add and a test of it
// that fails if cond is true. It gives the check of an edit that appends a
// test to that test's file, all with one cache, and the metrics lines of
// each. GOFLAGS is cleared, as for the contract rows (#166).
func addingTests(t *testing.T, cond string) func(added string) (judge.Verdict, func(msg string) []map[string]any) {
	t.Helper()
	old := "package calc\n\nimport \"testing\"\n" + addTest("TestOld", cond)
	dir, cache := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/calc_test.go": old,
	}), t.TempDir()
	return func(added string) (judge.Verdict, func(string) []map[string]any) {
		metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
		c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "TODD_CACHE=" + cache, "GOFLAGS="})
		got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", old+added)
		return got, func(msg string) []map[string]any { return metricsNamed(t, metrics, msg) }
	}
}

// The mutants of an added test's check are of the tree before the edit, so
// their run names only tests which that tree has, and goes through the
// pass-one helper (#2126). The verdict says whether the added test detects a
// mutant that no test detected before (Q58).
func TestAnAddedTestIsJudgedThroughTheHelper(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, old, cause, reason string }{
		{"it detects more", "Add(2, 3) == 100", "test-added", "the new tests detect calc/calc.go:4 "},
		{"it detects nothing more", "Add(2, 3) != 5", "test-redundant", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, lines := addingTests(t, tc.old)(addTest("TestNew", "Add(2, 3) != 5"))

			if got.Verdict != "allow" || got.Cause != tc.cause || !strings.HasPrefix(got.Reason, tc.reason) || (tc.reason == "") != (got.Reason == "") {
				t.Errorf("got %+v, want allow %s, reason %q", got, tc.cause, tc.reason)
			}
			runs := lines("pass 1 run")
			if len(runs) == 0 {
				t.Error("no pass 1 run")
			}
			for _, r := range runs {
				if r["path"] != "helper" || r["preamble why"] != nil {
					t.Errorf("pass 1 run %v; want the helper's, with no reason", r)
				}
			}
		})
	}
}

// A second, different new test on the same base takes the answers that the
// first one's check stored: the added test is no part of their key (#2126).
func TestASecondAddedTestTakesTheStoredAnswersOfTheFirst(t *testing.T) {
	t.Parallel()
	add := addingTests(t, "Add(2, 3) == 100")
	if got, _ := add(addTest("TestNew", "Add(2, 3) != 5")); got.Cause != "test-added" {
		t.Fatalf("first: got %+v, want test-added", got)
	}

	got, lines := add(addTest("TestOther", "Add(4, 3) != 7"))

	if got.Verdict != "allow" || got.Cause != "test-added" {
		t.Errorf("second: got %+v, want allow test-added", got)
	}
	if runs := lines("pass 1 run"); len(runs) != 0 {
		t.Errorf("pass 1 runs %v; want none", runs)
	}
	hits := 0
	for _, h := range lines("store hit") {
		if h["store"] == "map pass one" {
			hits++
		}
	}
	if hits != 1 {
		t.Errorf("%d answers of Add taken from the store, want 1", hits)
	}
}
