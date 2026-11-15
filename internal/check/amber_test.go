package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A test edit that makes an amber tree red is allowed, also when a test it
// changed passes after (#527): the tree before it does not build, so no test
// of it caught a mutant the edit could lose.
func TestTestEditFromAmberToRedAllowed(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	amber := "package calc\n\nimport \"testing\"\n\nfunc check(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(got)\n\t}\n}\n\nfunc TestAdd(t *testing.T) {\n\tcheck(t, Add(2, 3))\n}\n\nfunc TestRed(t *testing.T) {\n\tcheck(t, Add(1, 1), 3)\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n",
	})
	fixture.WriteFile(t, root+"/calc_test.go", amber)

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", strings.Replace(amber, "check(t, Add(2, 3))", "check(t, Add(2, 3), 5)", 1))

	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %+v, want allow red", got)
	}
}

// plainRuns sets an exec prefix that logs each plain test run of a tree
// whose calc_test.go has marker, and returns the log's path.
func plainRuns(t *testing.T, marker string) string {
	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n\"go test \"*) grep -q '"+marker+"' calc_test.go && echo \"$*\" >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODD_EXEC", prefix)
	return log
}

const add = "\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"

// A test edit that makes a green tree red, with a changed test that passes,
// runs no plain tests of the tree before it: its coverage map tells all.
func TestTestEditFromGreenToRedSkipsRerun(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	log := plainRuns(t, "want 5")
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"" + add,
	})

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\""+strings.Replace(add, "want 5", "Add(2, 3) should be 5", 1)+"\nfunc TestRed(t *testing.T) {\n\tt.Fatal(\"red\")\n}\n")

	runs, _ := os.ReadFile(log) // no log: no run
	if got.Verdict != "allow" || got.Cause != "red" || len(runs) > 0 {
		t.Errorf("got %+v, plain runs of the tree before %q; want allow red, none", got, runs)
	}
}

// A test edit that makes a timed-out tree red is denied as before, without
// a plain run of the tree before it (#527): it would only time out again.
func TestTestEditFromTimeoutToRedSkipsRerun(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	log := plainRuns(t, "Sleep")
	root := fixture.Committed(t, map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		// go test's own timeout starts in m.Run: every run hangs until todd's
		"calc_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestMain(m *testing.M) {\n\ttime.Sleep(time.Minute)\n\tos.Exit(m.Run())\n}" + add,
	})
	// Another test file, not committed: the tree is not clean, so no map of
	// HEAD is saved first (#259), which would hang as well.
	fixture.WriteFile(t, filepath.Join(root, "other_test.go"), "package calc\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) {}\n")

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\""+strings.Replace(add, "want 5", "Add(2, 3) should be 5", 1)+"\nfunc TestRed(t *testing.T) {\n\tt.Fatal(\"red\")\n}\n")

	runs, _ := os.ReadFile(log) // no log: no run
	if got.Verdict != "deny" || got.Cause != "todd-error" || len(runs) > 0 {
		t.Errorf("got %+v, plain runs of the tree before %q; want deny todd-error, none", got, runs)
	}
}
