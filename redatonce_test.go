package todd_test

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cachedir"
	committed "github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A new test file whose test fails is red at once, without a refresh of the
// coverage map, if its package has each of its imports already (#2361). With
// a new import the package has to run as a whole, so the map is refreshed.
// Toy does not name the declarations of a test file, so there a new test file
// always makes its package run whole: only real Go shows the difference.
func TestNewFailingTestFileIsRedAtOnce(t *testing.T) {
	t.Parallel()
	const sub = "\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
	for name, tc := range map[string]struct {
		content   string
		refreshes int
	}{
		"known imports": {"package calc\n\nimport \"testing\"" + sub, 0},
		"a new import":  {"package calc\n\nimport (\n\t_ \"strings\"\n\t\"testing\"\n)" + sub, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := committed.Committed(t, map[string]string{
				"go.mod":            "module example.com/m\n\ngo 1.24\n",
				"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 0 }\n",
				"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
			})
			t.Cleanup(func() { cachedir.Drop(root) }) // the record is in the user's cache: a parallel test cannot set HOME
			l := golang.Go{}
			c := runner.ForEdit(gitAdapter, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="}), l, root)
			base.EnsureMap(runwire.Kept, gitAdapter, l, c, root)
			refreshes := 0

			s, problem := result.StateThen(runwire.Kept, gitAdapter, l, c, root, map[string]string{"calc/sub_test.go": tc.content}, false, func() { refreshes++ })

			if s.Result != lang.Red || problem != "" || refreshes != tc.refreshes {
				t.Errorf("got %v %q (%s) after %d refreshes, want red after %d", s.Result, s.Cause, problem, refreshes, tc.refreshes)
			}
		})
	}
}
