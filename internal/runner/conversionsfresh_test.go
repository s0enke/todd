package runner

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// convertsFresh is converts whose command prints each file of its fresh
// directory helper.
type convertsFresh struct{ converts }

func (convertsFresh) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Fresh: "helper", Files: map[string][]byte{"helper/own": nil}, Argv: []string{"find", "helper", "-type", "f"}}
}

// The helper's directory holds nothing of the project (#1481): not what the
// project has there, nor what it links to.
func TestConversionsRunsInAFreshDir(t *testing.T) {
	t.Parallel()
	planted, linked := t.TempDir(), t.TempDir()
	fixture.WriteFile(t, filepath.Join(planted, "helper/sub/planted"), "x\n")
	outside := t.TempDir()
	fixture.WriteFile(t, filepath.Join(outside, "planted"), "x\n")
	linkAt(t, filepath.Join(linked, "helper"), outside)
	for name, root := range map[string]string{"files": planted, "a link": linked} {
		got, err := Conversions(git.Adapter{}, convertsFresh{}, ConfigFrom(nil), root, nil)(nil)

		if want := []lang.Line{{File: "helper/own"}}; err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: got %v (%v), want %v", name, got, err, want)
		}
	}
	holds(t, filepath.Join(outside, "planted"), "x\n")
}

// convertsUnfresh is converts whose fresh directory can't be removed: no
// path holds a NUL.
type convertsUnfresh struct{ converts }

func (convertsUnfresh) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Fresh: "\x00", Argv: []string{"echo", "calc.toy"}}
}

// A directory todd can't make fresh is no answer (#1481).
func TestConversionsWithoutAFreshDir(t *testing.T) {
	t.Parallel()
	if got, err := Conversions(git.Adapter{}, convertsUnfresh{}, ConfigFrom(nil), t.TempDir(), nil)(nil); err == nil {
		t.Errorf("got %v, want an error", got)
	}
}
