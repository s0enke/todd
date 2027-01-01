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

// fingerprinted is toy with a toolchain fingerprint, so a map that holds
// another environment is of another toolchain.
type fingerprinted struct{ toy.Toy }

func (fingerprinted) Fingerprint() []string { return []string{"echo", "1"} }

// mapElsewhere is a repo of files, its last green, whose map was built in
// another environment and has every unit of units.
func mapElsewhere(t *testing.T, files map[string]string, units []lang.Unit) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	m := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{}, Tests: map[string]covermap.TestFile{}, Environment: "another"},
		Map:  lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units},
	}
	for f, s := range files {
		m.Tree.Files[f] = covermap.FileHash([]byte(s))
		if tests, _ := (toy.Toy{}).Tests([]byte(s)); len(tests) > 0 {
			m.Tree.Tests[f] = covermap.TestFile{Tests: tests}
		}
	}
	if err := runwire.Kept.SaveLastGreen(root, m); err != nil {
		t.Fatal(err)
	}
	return root
}

// A removal's end is not judged on a last green's map of another
// environment (#1833): the todd-error names the way out, whose green
// production edit maps the tree in the check's environment.
func TestRemovalEndWithAMapOfAnotherEnvironmentNamesTheWayOut(t *testing.T) {
	root := mapElsewhere(t, map[string]string{"calc.toy": sinceCalc, "calc_test.toy": sinceTests}, []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
	})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), strings.Replace(sinceCalc, "sub() {\n\techo $(($1 - $2))\n}\n", "", 1))
	c := headConfig()
	all := func(cov lang.CoverageMap) lastGreenRun {
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), fingerprinted{}, c, root, nil, mutation.SelectionFacts{}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, fingerprinted{}, c, root, "calc_test.toy", sinceAdd, all))

	const want = "todd has no map of the last green that it can move through this removal: put calc.toy back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again (#1689)"
	if got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %s %q, want a todd-error %q", got.Cause, got.Reason, want)
	}
}
