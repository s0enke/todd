package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit's judging of the test files changed since the last
// green confirms there only what pass two leaves, up to the first that
// stands (#1504): test_keep checked both lines of keep() at the last green
// and checks nothing on disk, so both mutants are lost, and one run alone
// confirms the first.
func TestChangedTestsSinceConfirmsLeftUpToFirst(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n\techo more\n}\n"
	const other = "other() {\n\techo other\n}\n"
	const test = ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = \"$(printf 'kept\\nmore')\" ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": keep, "other.toy": other, "keep_test.toy": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(test))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"keep.toy": hash(keep), "other.toy": hash(other), "keep_test.toy": hash(test)},
			Tests: map[string]covermap.TestFile{"keep_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 3}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "keep_test.toy"), ". ./keep.toy\ntest_keep() {\n\tkeep >/dev/null\n}\n")
	c := headConfig()
	heard := hear(&c)

	got := ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "other.toy", "other() {\n\techo else\n}\n")

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "(confirmed alone)") {
		t.Errorf("got %+v, want test-weakened naming the mutant confirmed alone", got)
	}
	if confirms := eventsOf[domainevent.LostConfirmed](heard); len(confirms) != 1 || confirms[0].Candidates != 2 || confirms[0].Tried != 1 {
		t.Errorf("got %+v, want the lost confirmed once, with 2 candidates, 1 tried", confirms)
	}
}
