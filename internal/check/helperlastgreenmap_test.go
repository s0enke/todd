package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A green edit of a testing helper moves the last green and leaves its map
// behind. A test edit from amber to green is judged against that last green
// all the same (Q116, #1689): the helper is test code there too (Q104).
func TestAmberToGreenAfterAGreenHelperEditIsJudged(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const (
		calc     = "add() {\n\techo $(($1 + $2))\n}\n"
		helper   = "#toy:testing\nwant() {\n\techo 5\n}\n"
		addTest  = ". ./calc.toy\n. ./fake/fake.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = \"$(want)\" ]\n}\n"
		zeroTest = "test_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
	)
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": addTest + zeroTest, "fake/fake.toy": helper})
	step := func(file, content, cause string) {
		t.Helper()
		if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, file, content); v.Verdict != "allow" || v.Cause != cause {
			t.Fatalf("%s: got %s %q (reason %q), want allow %q", file, v.Verdict, v.Cause, v.Reason, cause)
		}
		fixture.WriteFile(t, filepath.Join(root, filepath.FromSlash(file)), content)
	}
	step("calc.toy", strings.Replace(calc, "$1 + $2", "$2 + $1", 1), "refactor") // writes the last green's map
	edited := strings.Replace(helper, "echo 5", "echo $((2 + 3))", 1)
	step("fake/fake.toy", edited, "refactor")
	r, _ := base.Load(root)
	if m, ok := base.Map(runwire.Kept, toy.Toy{}, runner.WithProject(git.Adapter{}, runner.LoadConfig(), root), root); !ok || r.Files["fake/fake.toy"] == m.Tree.Files["fake/fake.toy"] {
		t.Fatal("the last green's map is of the edited helper: the test shows nothing")
	}

	step("calc_test.toy", strings.Replace(addTest, "\t[ ", "\tif [ ", 1), "amber")
	step("calc_test.toy", addTest, "refactor")
}
