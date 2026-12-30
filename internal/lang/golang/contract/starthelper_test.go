package contract

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The case of 2026-12-25 (#1642, #1700): the record is of another branch, and
// the agent adds a red test to a testing helper package. todd makes one
// start, before that test. The helper's edit is then a refactor (Q104), at
// once or after the agent took the red test back. This is the wiring with
// Go's real tools; the start scenarios of the catalogue pin it on toy.
func TestAHelperEditAfterAStartIsARefactor(t *testing.T) {
	t.Parallel()
	const (
		helper = "calctest/sum.go"
		test   = "calctest/sum_test.go"
		stub   = "package calctest\n\nfunc Sum(a, b int) int {\n\treturn 0\n}\n"
		real   = "package calctest\n\nfunc Sum(a, b int) int {\n\treturn a + b\n}\n"
		red    = "package calctest\n\nimport \"testing\"\n\nfunc TestSum(t *testing.T) {\n\tif Sum(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
		none   = "package calctest\n"
	)
	files := map[string]string{
		"go.mod":               "module example.com/calc\n\ngo 1.24\n",
		"calc.go":              "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go":         "package calc\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/calctest\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tcalctest.Must(t, Add(2, 3) == 5)\n}\n",
		"calctest/calctest.go": "package calctest\n\nimport \"testing\"\n\nfunc Must(t *testing.T, ok bool) {\n\tt.Helper()\n\tif !ok {\n\t\tt.Fatal(\"not ok\")\n\t}\n}\n",
		helper:                 stub,
	}
	type step struct{ file, content, cause, after, start string }
	for _, tc := range []struct {
		name  string
		steps []step
	}{
		{"the helper makes the red test pass", []step{
			{test, red, "red", "red", "green"},
			{helper, real, "refactor", "green", ""},
		}},
		{"the red test is taken back first", []step{
			{test, red, "red", "red", "green"},
			{test, none, "refactor", "green", ""},
			{helper, real, "refactor", "green", ""},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture.Committed(t, files)
			t.Cleanup(func() { covcache.Drop(dir) }) // the record is in the user's cache: a parallel test cannot set HOME
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
			l := golang.Go{}
			other := base.DiskFiles(git.Adapter{}, l, dir)
			other["calc.go"] += "\n"
			r, _ := base.Next(l, base.Record{}, other, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(dir, r); err != nil {
				t.Fatal(err)
			}

			for i, s := range tc.steps {
				got := check.Check(git.Adapter{}, l, c, dir, s.file, s.content)

				if got.Verdict != "allow" || got.Cause != s.cause || got.After != s.after || got.Start != s.start {
					t.Fatalf("step %d: got %+v, want allow %s, after %s, start %q", i+1, got, s.cause, s.after, s.start)
				}
				fixture.WriteFile(t, filepath.Join(dir, s.file), s.content)
			}
		})
	}
}
