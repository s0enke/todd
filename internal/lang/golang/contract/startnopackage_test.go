package contract

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The first test file of a new project: the module has no package yet. The
// start of the check takes place, and the edit is judged (#2231).
func TestFirstTestOfAModuleWithoutAPackage(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n"})
	t.Cleanup(func() { covcache.Drop(root) }) // the record is in the user's cache: a parallel test cannot set HOME
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})

	got := check.Check(git.Adapter{}, golang.Go{}, c, root, "calc_test.go", "package m\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n")

	if got.Verdict != "allow" || got.Cause != "amber" || got.Start != "amber/zero-tests" {
		t.Errorf("got %s %q, start %q (%s); want allow amber after a start with zero tests", got.Verdict, got.Cause, got.Start, got.Reason)
	}
}
