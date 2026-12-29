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

// The map of a tree with an edit of a production file has that file's lines
// as the edit's content, not the disk's (#620, #1330): test_add ran lines
// 4-6, which are add only in the edited calc.toy.
func TestSelectionForReadsTheEditedFileFromItsContent(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	edit := "sub() {\n\techo $(($1 - $2))\n}\nadd() {\n\techo $(($1 + $2))\n}\n"
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, map[string]string{"calc.toy": edit}, SelectionFacts{File: "calc.toy", Content: edit})

	if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, []string{"test_add"}) {
		t.Errorf("got %+v, want test_add", got)
	}
}
