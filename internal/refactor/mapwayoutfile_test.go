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

// The way out fits the edit under judgement and the files changed (#1689):
// a file changed besides the edited one is no one edit, so it needs the map
// written again; with no code file changed, the other files go back.
func TestStaleLastGreenMapWayOutFitsTheEdit(t *testing.T) {
	const (
		round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
		test  = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
		stale = "the last green's map is of another version of round.toy (#1187): put "
		again = " back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again (#1689)"
	)
	for _, tc := range []struct {
		name, changed, file, content, want string
	}{
		{"a production edit", "round_test.toy", "round.toy", "# Rounds.\n" + round, stale + "round_test.toy" + again},
		{"no code file changed", "rounds.txt", "round_test.toy", test + "# All.\n", stale + "rounds.txt" + again},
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
			fixture.WriteFile(t, filepath.Join(root, tc.changed), "# changed\n")

			got := judge.OfLost(LostByChangedTests(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, tc.file, tc.content))

			if got.Cause != "todd-error" || got.Reason != tc.want {
				t.Errorf("got %s %q, want a todd-error %q", got.Cause, got.Reason, tc.want)
			}
		})
	}
}
