package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
)

// changedFiles is a base that these files differ from.
type changedFiles struct {
	cycle.Base
	names []string
}

func (c changedFiles) ChangedBy(vcs.VCS, string) []string { return c.names }

// A production edit is judged by the map also as one edit, so its way out
// has the map written again with no other file changed (#1689).
func TestMapWayOutOfAProductionEditAloneMapsTheTreeAgain(t *testing.T) {
	since := changedFiles{names: []string{"round.toy"}}

	got := mapWayOut(nil, toy.Toy{}, "", "round.toy", since)

	if want := "then make a green edit that changes production code"; !strings.Contains(got, want) {
		t.Errorf("got %q, want it to name %q", got, want)
	}
}

// One edit covers one file. With a test file changed besides the edited one,
// the first edit goes amber and the second needs the map again, so the way
// out has it written (#1689).
func TestMapWayOutOfTwoChangedTestFilesMapsTheTreeAgain(t *testing.T) {
	since := changedFiles{names: []string{"half_test.toy", "round_test.toy"}}

	got := mapWayOut(nil, toy.Toy{}, "", "round_test.toy", since)

	if want := "then make a green edit that changes production code"; !strings.Contains(got, want) {
		t.Errorf("got %q, want it to name %q", got, want)
	}
}
