package result

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// failedUnderCoverage is a project whose test_add passes plainly, but
// the last green's map has it failed, running only zero.toy: it failed
// under coverage alone (#118).
func failedUnderCoverage(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyTest})
	saveFailedLastGreen(t, root, "zero.toy", toyZero)
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
	return root
}

// saveFailedLastGreen saves the last green's map of root: test_add failed,
// having run lines 1-3 of file, whose content the map's tree has.
func saveFailedLastGreen(t *testing.T, root, file, content string) {
	t.Helper()
	sum := sha256.Sum256([]byte(content))
	ran := []lang.Block{{File: file, From: 1, To: 3}}
	err := runwire.Kept.SaveLastGreen(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{file: hex.EncodeToString(sum[:])}},
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Failed: true, Ran: ran}}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

// After a green before-state, a unit the map has failed that fails now and
// passes plainly at the base counts: the edit broke it (#1514).
func TestAfterGreenFailedOnlyUnderCoverage(t *testing.T) {
	root := failedUnderCoverage(t)
	c := config()
	c.T0 = true

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc.toy": toySub})

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: test_add passes plainly at the base and fails after the edit", s.Result, problem, s.Units)
	}
}
