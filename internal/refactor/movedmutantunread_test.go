package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// survivorsRead is toy, which notes in read that a run of mutants gave its
// report.
type survivorsRead struct {
	toy.Toy
	read *bool
}

func (s survivorsRead) ParseSurvivors(report []byte) ([]lang.Mutant, error) {
	*s.read = true
	return s.Toy.ParseSurvivors(report)
}

// unreadAfter is a port that cannot read round.toy at a revision once after
// is true.
type unreadAfter struct {
	vcs.VCS
	after *bool
	err   error
}

func (u unreadAfter) File(root, rev, name string) ([]byte, error) {
	if *u.after && name == "round.toy" {
		return nil, u.err
	}
	return u.VCS.File(root, rev, name)
}

// A mutant of a kept line moves back to the file at the last green. When git
// fails to read that file, the edit is a todd-error with git's message, and
// no crash. A commit that git calls missing is such a failure here: the last
// green had the file a moment ago (#2162).
func TestOfGatedWithoutTheFileOfAMovedMutant(t *testing.T) {
	for _, err := range []error{errors.New("fatal: a lock"), vcs.ErrNoCommit} {
		t.Run(err.Error(), func(t *testing.T) { movedMutantUnread(t, err) })
	}
}

func movedMutantUnread(t *testing.T, failure error) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./keep.toy\ntest_other() {\n\t[ \"$(keep)\" = kept ]\n}\n"
	const b = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	root := fixture.Committed(t, map[string]string{"round.toy": round, "keep.toy": keep, "a_test.toy": a, "b_test.toy": b})
	tests, err := toy.Toy{}.Tests([]byte(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"round.toy": hash(round), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b)},
			Tests: map[string]covermap.TestFile{"b_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_round", Ran: []lang.Block{{File: "round.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "round.toy"), "half() {\n\techo $(($1 / 2))\n}\n"+round)
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= kept ]", "= lost ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), strings.Replace(b, "[ \"$(round 14)\" = 10 ]", "round 14 >/dev/null", 1))
	gate := func() judge.Verdict { return judge.Allowed("refactor", judge.State{Result: lang.Green}) }
	ran := new(bool)

	got := OfGated(runwire.Broker, runwire.Kept, unreadAfter{git.Adapter{}, ran, failure}, survivorsRead{read: ran}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if want := "git could not read round.toy at the last green (" + failure.Error() + "): run the same step again"; got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %+v, want a todd-error: %s", got, want)
	}
}
