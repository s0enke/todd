package contract

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A testing helper, a package whose code imports testing, is test code
// (#629): HEAD's map marks it and go list on the edited tree confirms it,
// so an edit that adds untested code to it is a test edit, a refactor.
// Once a production file imports it, in the tree but in no green one yet,
// the same edit is a production edit and denied: the edited tree's
// listing overrules the map.
func TestTestPackageEditIsATestEditUntilProductionImportsIt(t *testing.T) {
	t.Parallel()
	two := "package fixture\n\nimport \"testing\"\n\nfunc Two(testing.TB) int { return 2 }\n"
	add := "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
	for _, tc := range []struct{ name, calc, verdict, cause string }{
		{"only tests import it", add, "allow", "refactor"},
		{"a production file imports it now", "package calc\n\nimport \"example.com/calc/fixture\"\n\nvar Two = fixture.Two\n\nfunc Add(a, b int) int { return a + b }\n", "deny", "untested-change"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})
			dir := fixture.Committed(t, map[string]string{
				"go.mod":             "module example.com/calc\n\ngo 1.24\n",
				"calc.go":            add,
				"calc_test.go":       "package calc\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/fixture\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(fixture.Two(t), 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
				"fixture/fixture.go": two,
			})
			if _, problem := result.BeforeOf(base.Kept, git.Adapter{}, golang.Go{}, c, dir, nil); problem != "" { // HEAD's map, with its test packages
				t.Fatal(problem)
			}
			fixture.WriteFile(t, filepath.Join(dir, "calc.go"), tc.calc)

			got := check.Check(base.MapsFor, base.Kept, git.Adapter{}, golang.Go{}, c, dir, "fixture/fixture.go", two+"\nfunc Three() int { return 3 }\n")

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
		})
	}
}
