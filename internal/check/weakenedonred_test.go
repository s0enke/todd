package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

const strongAdd = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"

// listings counts the mutation tool's listing runs (--exec=true) in the
// metrics file.
func listings(t *testing.T, metrics string) int {
	t.Helper()
	f, err := os.Open(metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var line struct {
			Msg  string
			Argv []string
		}
		if err := d.Decode(&line); err != nil {
			t.Fatal(err)
		}
		if line.Msg == "tool run" && slices.Contains(line.Argv, "--exec=true") {
			n++
		}
	}
	return n
}

// A test edit after which the tests pass is judged as a refactor step only:
// the search for weakened tests (Q71), which lists the mutants of what the
// changed tests ran, is for an edit after which they are red.
func TestTestEditGreenListsNoMutants(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": strongAdd,
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(golang.Go{}, c, root, "calc_test.go", strings.Replace(strongAdd, "want 5", "Add(2, 3) should be 5", 1))

	if n := listings(t, c.Metrics); got.Verdict != "allow" || got.Cause != "refactor" || n != 0 {
		t.Errorf("got %+v and %d mutant listings, want allow refactor and none", got, n)
	}
}

// A test edit after which the tests are red that loses one mutant (TestAdd
// no longer checks Add) is denied as weakened.
func TestTestEditRedLosingOneMutantDenied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	red := "\nfunc TestRed(t *testing.T) {\n\tt.Fatal(\"red\")\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": strongAdd,
	})

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"+red)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
