package cycle

import (
	"maps"
	"path/filepath"
	"testing"
)

// The kept lines need no temp file (#555, #1194): with no temp dir, the
// kept line still maps to its new line. It sets TMPDIR: not parallel.
func TestKeptLinesNeedNoTempDir(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	kept, problem := KeptLines("calc/calc.go", []byte("a\nb\n"), []byte("x\na\nc\n"))

	if problem != "" || !maps.Equal(kept, map[int]int{1: 2}) {
		t.Errorf("got %v, %q; want line 1 kept as line 2", kept, problem)
	}
}
