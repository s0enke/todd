package cycle

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The changed lines need no temp file (#555; a write failed on a full disk,
// #641): with no temp dir, the added lines still count as changed. It sets
// TMPDIR: not parallel.
func TestChangedLinesNeedNoTempDir(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"calc/calc.go": "package calc\n"})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	changed := ChangedLines(VCS, dir, Rev("HEAD"), "calc/calc.go", "package calc\n\nvar x = 1\n")

	if !maps.Equal(changed, map[int]bool{2: true, 3: true}) {
		t.Errorf("got %v; want lines 2 and 3 changed", changed)
	}
}
