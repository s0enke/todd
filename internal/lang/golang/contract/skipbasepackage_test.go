package contract

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// maplessGo is Go whose coverage map run fails.
type maplessGo struct{ golang.Go }

func (maplessGo) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", "exit 1"}}
}

// With no map, go list names the package of the changed test, other's
// TestAdd (#1921). So sub's TestAdd, which the edit to calc.go broke, is
// not taken for it, though the changed test gives no unit in Go's run: a
// build constraint excludes its file, it is skipped, or its package's
// TestMain exits non-zero (#1917). The step that builds again is denied.
// #1921 asks for these verdicts on real Go, as an exception to Q127: the
// unit tests in internal/check fake a run without the unit, and the
// catalogue's rows check no verdict. Only this test shows that Go's real run
// gives no unit in these cases and that the check then uses go list's answer.
func TestBrokenTestOfAChangedTestsNameIsFoundWithoutAMap(t *testing.T) {
	t.Parallel()
	const (
		other = "package other\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tt.Log(\"was\")\n}\n"
		wip   = "package wip\n\nfunc Double(n int) int {\n\treturn n * 2\n}\n"
	)
	changed := strings.Replace(other, "was", "is", 1)
	for name, tc := range map[string]struct {
		was, is string // other/other_test.go at the skip base, and changed
		main    string // other/main_test.go
	}{
		"a build constraint excludes its file": {"//go:build never\n\n" + other, "//go:build never\n\n" + changed, "package other\n"},
		"it is skipped":                        {other, strings.Replace(other, "t.Log(\"was\")", "t.Skip(\"later\")", 1), "package other\n"},
		"its package's TestMain exits":         {other, changed, "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(*testing.M) {\n\tos.Exit(1)\n}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := fixture.Committed(t, map[string]string{
				"go.mod":              "module example.com/calc\n\ngo 1.24\n",
				"calc.go":             "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
				"sub/sub_test.go":     "package sub\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
				"other/other_test.go": tc.was,
				"other/main_test.go":  tc.main,
				"wip/wip.go":          "package wip\n\nfunc Double(n int) int {\n\treturn m * 2\n}\n", // does not build
			})
			l := maplessGo{}
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})
			if err := base.Skipped(git.Adapter{}, l, root); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a - b\n}\n")
			fixture.WriteFile(t, filepath.Join(root, "other/other_test.go"), tc.is)

			got := check.Check(git.Adapter{}, l, c, root, "wip/wip.go", wip)

			if got.Verdict != "deny" || got.Cause != "breaks-passing-test" || !strings.Contains(got.Reason, "TestAdd passed before the edits to calc.go, other/other_test.go, wip/wip.go") {
				t.Errorf("got %+v, want a deny breaks-passing-test for TestAdd", got)
			}
			if _, ok := base.Map(l, runner.ForEdit(c, l, root), root); ok {
				t.Error("the check has a map, want none")
			}
		})
	}
}
