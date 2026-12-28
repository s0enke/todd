package passone

import (
	"os"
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

// caughtByTests is a test file whose TestAdd alone pins Add; TestNote runs it
// and prints note.
func caughtByTests(add, note string) string {
	return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t" + add + "\n}\n\nfunc TestNote(t *testing.T) {\n\tt.Log(\"" + note + "\", Add(2, 3))\n}\n"
}

const pinsAdd = "if Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}"

// caughtByChecks is a committed package with production code and these tests,
// a check of an edit of its test file that is written when it is allowed, and
// the count of the starts of the pass-one helper so far, which the exec prefix
// logs. GOFLAGS is cleared, as for the contract rows (#166).
func caughtByChecks(t *testing.T) (edit func(content string) judge.Verdict, starts func() int) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "helper.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*.todd-passone/main.go*) echo >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/calc_test.go": caughtByTests(pinsAdd, "sum"),
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	edit = func(content string) judge.Verdict {
		got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", content)
		if got.Verdict == "allow" {
			fixture.WriteFile(t, filepath.Join(dir, "calc/calc_test.go"), content)
		}
		return got
	}
	return edit, func() int {
		b, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return strings.Count(string(b), "\n")
	}
}

// Two edits in a row of a test in a package with production code (#2134): the
// first stores that TestAdd caught the mutants of Add, so the second, which
// leaves TestAdd as it is, starts no helper.
func TestSecondTestEditStartsNoHelper(t *testing.T) {
	t.Parallel()
	edit, starts := caughtByChecks(t)
	if got := edit(caughtByTests(pinsAdd, "the sum")); got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("first edit: got %+v, want allow refactor", got)
	}
	first := starts()

	got := edit(caughtByTests(pinsAdd, "its sum"))

	if n := starts() - first; got.Verdict != "allow" || got.Cause != "refactor" || first == 0 || n != 0 {
		t.Errorf("second edit: got %+v; starts of the helper: %d, then %d; want allow refactor and some, then none", got, first, n)
	}
}

// The stored answers name TestAdd, and then TestAdd loses its check (#2134):
// the edit is denied.
func TestTheNamingTestLosesItsCheck(t *testing.T) {
	t.Parallel()
	edit, _ := caughtByChecks(t)
	if got := edit(caughtByTests(pinsAdd, "the sum")); got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("first edit: got %+v, want allow refactor", got)
	}

	got := edit(caughtByTests("_ = Add(2, 3)", "the sum"))

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
