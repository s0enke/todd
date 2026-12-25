package cycle

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The files of a diff-mode run without what only that run needs are the
// files of the check again (#1789): no base version and no list of new
// files. Files that Diffing did not extend stay as they are.
func TestUndiffedIsTheFilesOfTheCheck(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc/calc.go": "package calc\n"})
	files := map[string]string{"calc/calc.go": "package calc\n\nvar x = 1\n", "calc/mul.go": "package calc\n"}
	_, extended := Diffing(VCS, diffTool{}, root, Rev("HEAD"), files)
	if len(extended) != 4 {
		t.Fatalf("Diffing gave %v, want the two files, a base version and the list", extended)
	}

	for name, in := range map[string]map[string]string{"extended": extended, "plain": files} {
		if got := Undiffed(in); !maps.Equal(got, files) {
			t.Errorf("%s: got %v, want %v", name, got, files)
		}
	}
	if len(extended) != 4 {
		t.Errorf("Undiffed changed its argument to %v", extended)
	}
}
