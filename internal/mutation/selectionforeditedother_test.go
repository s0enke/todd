package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The edited production file's lines are the edit's, where the disk has
// another function (#620, #1330): test_add ran lines 4-6, add in the edit
// and sub on disk, and test_sub ran lines 1-3, sub in the edit and add on
// disk.
func TestSelectionForReadsTheEditedFileWhereTheDiskDiffers(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	sub := "sub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add + sub})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, map[string]string{"calc.toy": sub + add}, SelectionFacts{File: "calc.toy", Content: sub + add})

	if got := s.For(".", []string{"add"}).Tests; !slices.Equal(got, []string{"test_add"}) {
		t.Errorf("tests %q, want only test_add", got)
	}
}
