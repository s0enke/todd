package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A test edit that changes TestAdd and leaves an import no test uses breaks
// the build (amber); the next one removes only that import (#1158). That
// edit changes no test, so its check on the last green mutates nothing: no
// "pass 1" metrics line, not a run of every package the package's tests
// reach (TestNeg reaches neg). GOFLAGS is cleared, as for the contract rows
// (#166).
func TestUnusedImportRemovalRunsNoPassOne(t *testing.T) {
	t.Parallel()
	const test = "package calc\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/neg\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestNeg(t *testing.T) {\n\tif neg.Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"neg/neg.go":   "package neg\n\nfunc Neg(a int) int { return -a }\n",
		"calc_test.go": test,
	})
	cache := t.TempDir()
	config := func(metrics string) runner.Config {
		return runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_METRICS=" + metrics, "TODD_CACHE=" + cache, "GOFLAGS="})
	}
	// The last green as the green gate leaves it: its record and, beside
	// it, the map the gate's run built.
	c := config(filepath.Join(t.TempDir(), "metrics.jsonl"))
	if _, problem := runner.UnitsMap(golang.Go{}, c, root, nil); problem != "" {
		t.Fatal(problem)
	}
	base.Recorded(golang.Go{}, c, root, "calc_test.go", test, judge.Allowed("green", judge.State{Result: lang.Green}))
	changed := strings.Replace(test, "Add(2, 3) != 5", "Add(1, 1) != 2", 1)
	broken := strings.Replace(changed, "import (\n", "import (\n\t\"strings\"\n", 1)
	if got := check.Check(golang.Go{}, config(filepath.Join(t.TempDir(), "metrics.jsonl")), root, "calc_test.go", broken); got.Verdict != "allow" || got.Cause != "amber" {
		t.Fatalf("changing TestAdd, leaving the import unused: got %+v, want allow amber", got)
	}
	write(t, filepath.Join(root, "calc_test.go"), broken)
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")

	got := check.Check(golang.Go{}, config(metrics), root, "calc_test.go", changed)

	if got.Verdict != "allow" {
		t.Fatalf("removing the import: got %+v, want allow", got)
	}
	if lines := passOneLines(t, metrics); len(lines) != 0 {
		t.Errorf("pass 1 lines %v; want none", lines)
	}
}

// passOneLines are the messages of the metrics lines at path that start
// with "pass 1". A missing file fails t: the check logs at least its
// "check" line.
func passOneLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var msgs []string
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(rec.Msg, "pass 1") {
			msgs = append(msgs, rec.Msg)
		}
	}
	return msgs
}
