package refactor

import (
	"path/filepath"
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

// The todd-error about the last green's map names the way out: the code
// files changed since then to put back, and a green production edit unless
// the edited test file is the only one of them (Q135, #1689).
func TestStaleLastGreenMapNamesTheWayOut(t *testing.T) {
	const (
		round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
		test  = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
		red   = test + "test_red() {\n\t[ \"$(round 25)\" = 99 ]\n}\n" // the tree before the edit
		stale = "the last green's map is of another version of round.toy (#1187): put "
		back  = " back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then "
	)
	for _, tc := range []struct {
		name    string
		changed map[string]string
		want    string
	}{
		{"tests only", map[string]string{"README.md": "Rounds.\n", "round_test.toy": red},
			stale + "round_test.toy" + back + "make the whole change in one edit (#1689)"},
		{"production too", map[string]string{"README.md": "Rounds.\n", "half.toy": "half() {\n\techo $(($1 / 2))\n}\n", "round_test.toy": red},
			stale + "half.toy round_test.toy" + back + "make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again (#1689)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"round.toy": round, "round_test.toy": test}
			root := fixture.Committed(t, files)
			last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, last); err != nil {
				t.Fatal(err)
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{
				Tree: covermap.Tree{Files: map[string]string{"round.toy": covermap.FileHash([]byte("# older\n" + round)), "round_test.toy": covermap.FileHash([]byte(test))}},
				Map:  lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 3, To: 3}}}}},
			}); err != nil {
				t.Fatal(err)
			}
			for f, s := range tc.changed {
				fixture.WriteFile(t, filepath.Join(root, f), s)
			}

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "round_test.toy", test, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, func() judge.Verdict { return judge.Allow("refactor") })

			if got.Cause != "todd-error" || got.Reason != tc.want {
				t.Errorf("got %s %q, want a todd-error %q", got.Cause, got.Reason, tc.want)
			}
		})
	}
}
