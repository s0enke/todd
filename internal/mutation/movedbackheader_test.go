package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A hunk header that names no line of the file moves nothing back: its
// context lines must not count from line 0 to a line Kept knows (roborev
// 1411).
func TestMovedBackHeader(t *testing.T) {
	for _, tc := range []struct {
		name string
		diff string
	}{
		{"no line", "@@ x @@\n a\n-b\n+B\n"},
		{"nothing after @@", "@@ \n a\n-b\n+B\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MovedBack(lang.Mutant{Line: 1, Diff: tc.diff}, "b\n", map[int]int{1: 1})

			if got != (lang.Mutant{}) || ok {
				t.Errorf("got %+v, %v, want nothing", got, ok)
			}
		})
	}
}

// A hunk that starts at line 0 names no line either (roborev 1417).
func TestMovedBackHeaderZero(t *testing.T) {
	got, ok := MovedBack(lang.Mutant{Line: 1, Diff: "@@ -0,2 +1,2 @@\n a\n-b\n+B\n"}, "b\n", map[int]int{1: 1})

	if got != (lang.Mutant{}) || ok {
		t.Errorf("got %+v, %v, want nothing", got, ok)
	}
}
