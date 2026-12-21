package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/added"
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Adding a test right after another test edit, with no production edit
// between them, takes the old tests' pass one from the detection map
// (#660, Q94): the second add calls mutago not once. Both adds are in e2e,
// whose tests are not the mutated package's. The exec prefix logs each
// mutation run. GOFLAGS is cleared, as for the contract rows (#166).
func TestSecondAddTakesPassOneFromTheMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e2e := "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\t_ = calc.Double(2)\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Double(a int) int {\n\treturn a * 2\n}\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\t_ = Double(2)\n}\n",
		"e2e/e2e_test.go": e2e,
	})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	c.Base = "HEAD"
	runs := func() int {
		b, _ := os.ReadFile(log) // none yet: no run
		return strings.Count(string(b), "\n")
	}
	add := func(content string) {
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: golang.Go{}, Root: root}
		if _, problem := added.Of(base.MapsFor, base.Kept, git.Adapter{}, golang.Go{}, c, root, "e2e/e2e_test.go", content); problem != "" {
			t.Fatal(problem)
		}
	}
	once := e2e + "\nfunc TestE2EThree(t *testing.T) {\n\tif calc.Double(3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n"
	add(once)
	first := runs()
	fixture.WriteFile(t, filepath.Join(root, "e2e/e2e_test.go"), once)

	add(once + "\nfunc TestE2EFour(t *testing.T) {\n\tif calc.Double(4) != 8 {\n\t\tt.Fatal(\"want 8\")\n\t}\n}\n")

	if n := runs() - first; first == 0 || n != 0 {
		t.Errorf("mutation runs: first add %d, second %d; want some, then none", first, n)
	}
}
