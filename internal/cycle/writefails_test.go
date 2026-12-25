package cycle

import (
	"maps"
	"path/filepath"
	"testing"
)

// The changed lines need no temp file (#555; a write failed on a full disk,
// #641): with no temp dir, the added lines still count as changed. It sets
// TMPDIR: not parallel.
func TestChangedLinesNeedNoTempDir(t *testing.T) {
	dir, git := inMemory(t, map[string]string{"calc/calc.go": "package calc\n"}, nil)
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	changed := ChangedLines(git, dir, Rev(git.HeadID), "calc/calc.go", "package calc\n\nvar x = 1\n")

	if !maps.Equal(changed, map[int]bool{2: true, 3: true}) {
		t.Errorf("got %v; want lines 2 and 3 changed", changed)
	}
}
