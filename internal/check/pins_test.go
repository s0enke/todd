package check

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

const pinsAdd = "\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"

// PrintResult prints a green project's result as JSON on stdout (#654): the
// tests run in a shadow copy, with the project root as TODD_ROOT, which
// only the root has .git in (#287).
func TestPrintResultGreen(t *testing.T) {
	t.Setenv("TODD_EXEC", `test -d "$TODD_ROOT/.git" &&`)
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"" + pinsAdd,
	})
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()

	if problem := Result(golang.Go{}, runner.LoadConfig(), root); problem != "" {
		fmt.Fprintln(os.Stderr, "todd-error: "+problem)
		os.Exit(1)
	}

	b, err := os.ReadFile(out.Name())
	var got map[string]string
	if err != nil || json.Unmarshal(b, &got) != nil || len(got) != 2 || got["result"] != "green" || got["cause"] != "" {
		t.Errorf("stdout %q (%v), want {\"result\":\"green\",\"cause\":\"\"}", b, err)
	}
}

// A test edit that only adds a test goes on to the check of what the new
// test detects (#654): TestSub detects Sub's mutants, which no test did.
// One the refactor check denies stays denied, though it only adds a test:
// the run of the tests before the edit fails (the exec prefix fails every
// plain go test run of a tree without TestSub).
func TestTestEditAddingATest(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n\"go test \"*) grep -q TestSub calc_test.go || exit 3 ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	sub := "\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	old := "package calc\n\nimport \"testing\"" + pinsAdd
	for _, c := range []struct {
		name, prefix, verdict, cause string
	}{
		{"its tests ran before", "", "allow", "test-added"},
		{"its tests failed to run before", prefix, "deny", "todd-error"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", c.prefix)
			root := fixture.Committed(t, map[string]string{
				"go.mod":       "module example.com/calc\n\ngo 1.24\n",
				"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
				"calc_test.go": old,
			})
			// Not committed: the tree is not clean, so no map of HEAD is
			// saved first (#259), which the prefix would fail as well.
			fixture.WriteFile(t, filepath.Join(root, "other_test.go"), "package calc\n")

			got := Check(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", old+sub)

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %+v, want %s %s", got, c.verdict, c.cause)
			}
		})
	}
}
