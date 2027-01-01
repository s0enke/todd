package todd_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	committed "github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// An edit on a red tree that adds only a failing test is denied if that test
// breaks another one, in a package where an edit before it added an import to
// a test file (#2359). The broken test is in the package of the new test, or
// in another package. Toy runs every package when one runs whole, so only real
// Go shows which package todd leaves out.
func TestRedTestEditBreaksAnotherTest(t *testing.T) {
	t.Parallel()
	const (
		add       = "func TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
		sub       = "\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
		subText   = "\nfunc TestSub(t *testing.T) {\n\tif strconv.Itoa(Sub(5, 3)) != \"2\" {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
		subLeaves = "\nfunc TestSubLeaves(t *testing.T) {\n\tleave(t)\n\tif Sub(9, 4) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
		one       = "package calc\n\nimport \"testing\"\n\n"
		two       = "package calc\n\nimport (\n\t\"strconv\"\n\t\"testing\"\n)\n\n"
		areaIs    = "func areaIs(t *testing.T, got, want int) {\n\tt.Helper()\n\tif got != want {\n\t\tt.Fatalf(\"got %d, want %d\", got, want)\n\t}\n}\n"
	)
	type step struct{ name, file, content, verdict, cause string }
	for name, tc := range map[string]struct {
		files map[string]string // beside go.mod, calc.go and calc_test.go
		steps []step
	}{
		"a test of its package": {
			map[string]string{
				"calc/zero_test.go": "package calc\n\nimport \"testing\"\n\nvar left bool\n\nfunc leave(t *testing.T) {\n\tt.Helper()\n\tleft = true\n}\n\nfunc TestZero(t *testing.T) {\n\tif left || Add(0, 0) != 0 {\n\t\tt.Fatal(\"want 0 and nothing left\")\n\t}\n}\n",
			},
			[]step{
				{"a failing test with a new import", "calc/calc_test.go", two + add + subText, "allow", "red"},
				{"only a test", "calc/calc_test.go", two + add + subText + subLeaves, "deny", "breaks-passing-test"},
			},
		},
		"a test of another package": {
			map[string]string{
				// An empty dir: todd's scan of the tree lists files only.
				"calc/leave_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc leave(t *testing.T) {\n\tt.Helper()\n\tif err := os.MkdirAll(\"../leak\", 0o755); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
				"geo/geo.go":         "package geo\n\nfunc Area(a, b int) int { return a * b }\n",
				"geo/help_test.go":   "package geo\n\nimport \"testing\"\n\n" + areaIs,
				"geo/geo_test.go":    "package geo\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestArea(t *testing.T) {\n\tif _, err := os.Stat(\"../leak\"); err == nil {\n\t\tt.Fatal(\"want no leak\")\n\t}\n\tareaIs(t, Area(2, 3), 6)\n}\n",
			},
			[]step{
				{"a failing test", "calc/calc_test.go", one + add + sub, "allow", "red"},
				{"a new import in the other package", "geo/help_test.go", "package geo\n\nimport (\n\t_ \"strings\"\n\t\"testing\"\n)\n\n" + areaIs, "allow", "red"},
				{"only a test", "calc/calc_test.go", one + add + sub + subLeaves, "deny", "breaks-passing-test"},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{
				"go.mod":            "module example.com/m\n\ngo 1.24\n",
				"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 0 }\n",
				"calc/calc_test.go": one + add,
			}
			for f, content := range tc.files {
				files[f] = content
			}
			root := committed.Committed(t, files)
			t.Cleanup(func() { cachedir.Drop(root) }) // the record is in the user's cache: a parallel test cannot set HOME
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
			for _, s := range tc.steps {
				got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, golang.Go{}, c, root, s.file, s.content)
				if got.Verdict != s.verdict || got.Cause != s.cause {
					t.Fatalf("%s: got %s %q (%s), want %s %q", s.name, got.Verdict, got.Cause, got.Reason, s.verdict, s.cause)
				}
				if got.Verdict == "allow" {
					committed.WriteFile(t, filepath.Join(root, s.file), s.content)
				}
			}
		})
	}
}
