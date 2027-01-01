package contract

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// A Go test helper that checks nothing since the last green reaches the
// tests that ran it there (#1864), by the lines of the map Go's own tools
// give: with its only line changed, and moved down by lines above it.
func TestChangedHelperReachesItsTests(t *testing.T) {
	const head = "package calc\n\nimport \"testing\"\n\n"
	const sig = "func check(t *testing.T, got, want int) {"
	for name, tt := range map[string]struct{ before, after string }{
		"one line": {head + sig + " if got != want { t.Fatal(\"no\") } }\n", head + sig + "}\n"},
		"moved":    {head + sig + "\n\tif got != want {\n\t\tt.Fatal(\"no\")\n\t}\n}\n", head + "// a\n// b\n// c\n// d\n" + sig + "\n\t_ = got\n}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
			const calc = "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
			files := map[string]string{
				"go.mod":        "module example.com/calc\n\ngo 1.24\n",
				"calc.go":       calc,
				"calc_test.go":  head + "func TestAdd(t *testing.T) {\n\tcheck(t, Add(2, 3), 5)\n}\n\nfunc TestSub(t *testing.T) {\n\tcheck(t, Sub(3, 2), 1)\n}\n",
				"check_test.go": tt.before,
			}
			root := fixture.Committed(t, files)
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
			c.Base = "HEAD"
			cov, problem := testrun.UnitsMap(runwire.Maps(runwire.Kept, git.Adapter{}, golang.Go{}, c), root, nil)
			if problem != "" {
				t.Fatal(problem)
			}
			last, _ := base.Next(golang.Go{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, last); err != nil {
				t.Fatal(err)
			}
			hashes := map[string]string{}
			for f, s := range files {
				hashes[f] = covermap.FileHash([]byte(s))
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{
				Tree: covermap.Tree{Files: hashes, Environment: runner.MapEnvironment(golang.Go{}, c, root)},
				Map:  cov,
			}); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "check_test.go"), tt.after)

			got := judge.OfLost(refactor.LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, root, "calc.go", strings.Replace(calc, "\treturn a + b\n", "\tsum := b + a\n\treturn sum\n", 1)))

			if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.go:") {
				t.Errorf("got %+v, want test-weakened naming calc.go", got)
			}
		})
	}
}
