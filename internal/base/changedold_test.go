package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// Record.Changed, until ChangedBy takes its place (#1666): a changed file
// and a new one.
func TestRecordChangedUntilChangedBy(t *testing.T) {
	committed := map[string]string{"calc.toy": add}
	root := fixture.Committed(t, committed)
	r, _ := Next(toy.Toy{}, Record{}, committed, Step{Allowed: true, Green: true, Judged: true})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
	fixture.WriteFile(t, filepath.Join(root, "new.toy"), mul)

	got := r.Changed(root)

	slices.Sort(got)
	if want := []string{"calc.toy", "new.toy"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
