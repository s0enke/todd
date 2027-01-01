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
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

const (
	slackCheck = "check() {\n\t[ \"$slack\" = 1 ] || [ \"$1\" = \"$2\" ]\n}\n"
	slackUsers = ". ./calc.toy\n. ./slack_test.toy\n. ./check_test.toy\ntest_add() {\n\tcheck \"$(add 2 3)\" 5\n}\ntest_sub() {\n\tcheck \"$(sub 3 2)\" 1\n}\n"
)

// slackRoot is a repo whose last green has a helper that names a variable of
// another test file; since then the helper moved down, its text unchanged,
// and the variable is slack.
func slackRoot(t *testing.T, slack string) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{"calc.toy": sinceCalc, "calc_test.toy": slackUsers, "slack_test.toy": "slack=0\n", "check_test.toy": slackCheck}
	root := fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(slackUsers))
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{}
	for f, s := range files {
		hashes[f] = covermap.FileHash([]byte(s))
	}
	check := lang.Block{File: "check_test.toy", From: 2, To: 2}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: hashes, Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: tests}}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, check}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}, check}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "check_test.toy"), "# a\n# b\n# c\n# d\n"+slackCheck)
	fixture.WriteFile(t, filepath.Join(root, "slack_test.toy"), slack)
	return root
}

// A changed variable reaches the tests that ran a helper that names it, by
// the helper's lines at the last green, of which the map is (#1864).
func TestChangedTestsSinceSearchesTheLastGreensTestFiles(t *testing.T) {
	for name, tt := range map[string]struct {
		slack, file, content, want string
	}{
		"changed since":   {"slack=1\n", "calc.toy", strings.Replace(sinceCalc, "\techo $(($1 + $2))\n", "\tx=$(($2 + $1))\n\techo $x\n", 1), "calc.toy:6"},
		"changed by edit": {"slack=0\n", "slack_test.toy", "slack=1\n", "calc.toy:"},
	} {
		t.Run(name, func(t *testing.T) {
			root := slackRoot(t, tt.slack)

			got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, tt.file, tt.content))

			if got.Cause != "test-weakened" || !strings.Contains(got.Reason, tt.want) {
				t.Errorf("got %+v, want test-weakened naming %s", got, tt.want)
			}
		})
	}
}

// The same at the end of a removal: the code those tests ran at the last
// green is judged, here an error since no test passes after the edit (#1864).
func TestLastGreenSearchesTheLastGreensTestFiles(t *testing.T) {
	for name, tt := range map[string]struct {
		slack, file, content string
	}{
		"changed since":   {"slack=1\n", "calc_test.toy", slackUsers},
		"changed by edit": {"slack=0\n", "slack_test.toy", "slack=1\n"},
	} {
		t.Run(name, func(t *testing.T) {
			root, cfg := slackRoot(t, tt.slack), headConfig()
			none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
				return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, cfg, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
			}

			got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, cfg, root, tt.file, tt.content, none))

			if got.Cause != "todd-error" || !strings.Contains(got.Reason, "calc.toy") {
				t.Errorf("got %+v, want todd-error naming calc.toy", got)
			}
		})
	}
}
