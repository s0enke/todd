package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// At the end of the file no context line follows the dropped comment: the
// kept line before it places the hunk at any distance (roborev 1414).
func TestMovedBackWidenedAtEnd(t *testing.T) {
	m := lang.Mutant{Line: 1, Diff: "@@ -1,3 +1,2 @@\n a\n // x\n-// c\n"}

	got, ok := MovedBack(m, "a\n// x\n// c\n", map[int]int{1: 1})

	want := lang.Mutant{Line: 1, Diff: "@@ -1 +1 @@\n a\n // x\n-// c\n"}
	if got != want || !ok {
		t.Errorf("got %+v, %v, want %+v, true", got, ok, want)
	}
}

// A hunk without a change moves nothing back: it would run as the
// unmutated code (roborev 1414).
func TestMovedBackContextOnly(t *testing.T) {
	got, ok := MovedBack(lang.Mutant{Line: 1, Diff: "@@ -1 +1 @@\n a\n"}, "a\n", map[int]int{1: 1})

	if got != (lang.Mutant{}) || ok {
		t.Errorf("got %+v, %v, want nothing", got, ok)
	}
}
