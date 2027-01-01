package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A test helper that changed since the last green reaches the tests that ran
// it there, by its lines at the last green (#1864): also when each line they
// ran is changed, and when a line they ran is kept at another line number.
func TestChangedTestsSinceFindsTheTestsOfAHelperByItsOldLines(t *testing.T) {
	const checks = "check() {\n\t[ \"$1\" = \"$2\" ]\n}\n"
	const nothing = "check() {\n\t:\n}\n"
	calcEdit := strings.Replace(sinceCalc, "\techo $(($1 + $2))\n", "\tx=$(($2 + $1))\n\techo $x\n", 1)
	for name, tt := range map[string]struct {
		before, after string // the helper file at the last green and on disk
		ran           int    // the last line of the helper that the tests ran, from line 2
		file, content string // the edit
		want          string
	}{
		"no executed line is kept":     {checks, nothing, 2, "calc.toy", calcEdit, "calc.toy:6"},
		"the kept line moved":          {helperFile, "# a\n# b\n# c\n# d\n" + nothing, 3, "calc.toy", calcEdit, "calc.toy:6"},
		"the edit is of the helper":    {checks, nothing, 2, "helper_test.toy", "check() {\n\ttrue\n}\n", "calc.toy:"},
		"the edit moves the kept line": {helperFile, nothing, 3, "helper_test.toy", "# a\n# b\n# c\n# d\n" + nothing, "calc.toy:"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": sinceCalc, "calc_test.toy": helperUsers, "helper_test.toy": tt.before}
			root := fixture.Committed(t, files)
			last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, last); err != nil {
				t.Fatal(err)
			}
			tests, err := toy.Toy{}.Tests([]byte(helperUsers))
			if err != nil {
				t.Fatal(err)
			}
			hashes := map[string]string{}
			for f, s := range files {
				hashes[f] = covermap.FileHash([]byte(s))
			}
			var helper []lang.Block
			for line := 2; line <= tt.ran; line++ {
				helper = append(helper, lang.Block{File: "helper_test.toy", From: line, To: line})
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{
				Tree: covermap.Tree{Files: hashes, Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: tests}}},
				Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
					{Package: ".", Test: "test_add", Ran: append([]lang.Block{{File: "calc.toy", From: 2, To: 2}}, helper...)},
					{Package: ".", Test: "test_sub", Ran: append([]lang.Block{{File: "calc.toy", From: 5, To: 5}}, helper...)},
				}},
			}); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "helper_test.toy"), tt.after)

			got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, tt.file, tt.content))

			if got.Cause != "test-weakened" || !strings.Contains(got.Reason, tt.want) {
				t.Errorf("got %+v, want test-weakened naming %s", got, tt.want)
			}
		})
	}
}
