package check

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// canned is Go whose mutation tool reports the file before (old tests) or
// after (the edited test) instead of running.
type canned struct {
	golang.Go
	before, after string
}

func (k canned) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `if grep -q 'should be' calc_test.go; then cp "$2" report.json; else cp "$1" report.json; fi`, "sh", k.before, k.after}, "report.json"
}

// TestsMutation reports as Mutation: the run of only some tests too (#497).
func (k canned) TestsMutation(dir string, funcs, _ []string, _ time.Duration) ([]string, string) {
	return k.Mutation(dir, funcs)
}

// A mutant lost by a test edit, killed before it and escaped after, runs
// again through todd's own runs with the package's tests before a verdict
// (#410): mutago counts a mutant that timed out as killed. One the old tests
// don't catch (an equivalent mutant) is no loss; one they do catch is; one
// whose run can't be judged is a problem.
func TestRefactorTestsRerunsLostMutants(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, diff, verdict, cause string
	}{
		{"timeout counted as killed", `@@ -4 +4 @@\n-\treturn a + b\n+\treturn b + a\n`, "allow", "refactor"},
		{"caught again", `@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n`, "deny", "test-weakened"},
		{"rerun fails", `@@ -9 +9 @@\n-\tnot in calc.go\n+\tnor this\n`, "deny", "todd-error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := fixture.Committed(t, map[string]string{
				"go.mod":       "module example.com/calc\n\ngo 1.24\n",
				"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
				"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
			})
			reports := t.TempDir()
			entry := `[{"mutator":{"mutatorName":"arithmetic/base","originalFilePath":"calc.go","originalStartLine":4},"diff":"` + tc.diff + `"}]`
			l := canned{before: filepath.Join(reports, "before.json"), after: filepath.Join(reports, "after.json")}
			for path, report := range map[string]string{l.before: `{"killed":` + entry + `}`, l.after: `{"escaped":` + entry + `}`} {
				if err := os.WriteFile(path, []byte(report), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			c := runner.LoadConfig()
			c.TestTimeout = 60 * time.Second
			edit := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"Add(2, 3) should be 5\")\n\t}\n}\n"

			got := checkRefactor(l, c, root, "calc_test.go", edit)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %s %q (%s), want %s %q", got.Verdict, got.Cause, got.Reason, tc.verdict, tc.cause)
			}
		})
	}
}
