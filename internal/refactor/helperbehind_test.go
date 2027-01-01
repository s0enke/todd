package refactor

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// weakHelper is the helper of helperBehind's test before the green test
// edit that made it check sub too.
const weakHelper = "check() {\n\t[ \"$1\" = \"$2\" ]\n}\n"

// helperBehind is a repo whose last green has a helper that checks sub, for
// test_add. A green test edit gave it that check, so the map still holds
// weakHelper and what test_add ran with it: no line of sub. An amber step
// put weakHelper back on disk (#1197).
func helperBehind(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const user = ". ./calc.toy\n. ./helper_test.toy\ntest_add() {\n\tcheck \"$(add 2 3)\" 5\n}\n"
	files := map[string]string{
		"calc.toy": sinceCalc, "calc_test.toy": user,
		"helper_test.toy": strings.Replace(weakHelper, "= \"$2\" ]", "= \"$2\" ] && [ \"$(sub 3 2)\" = 1 ]", 1),
	}
	root := fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(user))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{
				"calc.toy": covermap.FileHash([]byte(sinceCalc)), "calc_test.toy": covermap.FileHash([]byte(user)),
				"helper_test.toy": covermap.FileHash([]byte(weakHelper)),
			},
			Tests: map[string]covermap.TestFile{"calc_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "helper_test.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "helper_test.toy"), weakHelper)
	return root
}

// A helper weakened since the last green, of which the map holds an older
// version, is judged on what its tests ran at the last green (#1197): a
// production edit's green verdict and a cycle's end both see that sub lost
// its check, which the older map does not show.
func TestAHelperTheMapIsBehindInIsJudgedAtTheLastGreen(t *testing.T) {
	for name, judged := range map[string]func(root string) judge.Verdict{
		"a production edit's green verdict": func(root string) judge.Verdict {
			return judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", sinceCalc))
		},
		"a cycle's end": func(root string) judge.Verdict {
			return judge.OfLost(LostByChangedTests(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "helper_test.toy", weakHelper))
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := judged(helperBehind(t)); got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:5") {
				t.Errorf("got %+v, want test-weakened naming calc.toy:5", got)
			}
		})
	}
}

// mapRunFails is toy whose coverage map run fails.
type mapRunFails struct{ toy.Toy }

func (mapRunFails) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

// A map run that fails for a map behind its record is todd's error with the
// way out, for each reader (#1197, Q135).
func TestAFailedRunForAMapBehindNamesTheWayOut(t *testing.T) {
	for name, judged := range map[string]func(root string) judge.Verdict{
		"a production edit's green verdict": func(root string) judge.Verdict {
			return judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, mapRunFails{}, headConfig(), root, "calc.toy", sinceCalc))
		},
		"a cycle's end": func(root string) judge.Verdict {
			return judge.OfLost(LostByChangedTests(runwire.Broker, runwire.Kept, git.Adapter{}, mapRunFails{}, headConfig(), root, "helper_test.toy", weakHelper))
		},
		"the way back to green": func(root string) judge.Verdict {
			return judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, mapRunFails{}, headConfig(), root, "helper_test.toy", weakHelper, nil))
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := judged(helperBehind(t))
			if got.Cause != "todd-error" || !strings.Contains(got.Reason, "coverage map") || !strings.Contains(got.Reason, ": put helper_test.toy back to the last green's content") {
				t.Errorf("got %+v, want todd-error naming the coverage map run and the way out", got)
			}
		})
	}
}
