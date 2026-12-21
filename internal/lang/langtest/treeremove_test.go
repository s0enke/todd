package langtest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// The fact checks' tree takes a removal as Row.Check does: the file goes,
// and a later change still applies (#1684, roborev 2677).
func TestTreeRemove(t *testing.T) {
	dir := t.TempDir()

	err := tree(dir, map[string]string{"a.toy": "a\n", "b.toy": "b\n"}, []corpus.Change{
		{File: "a.toy", Remove: true},
		{File: "b.toy", Write: "c\n"},
	})

	_, gone := os.Stat(filepath.Join(dir, "a.toy"))
	b, _ := os.ReadFile(filepath.Join(dir, "b.toy"))
	if err != nil || !os.IsNotExist(gone) || string(b) != "c\n" {
		t.Errorf("err %v, a.toy %v, b.toy %q; want nil, gone, %q", err, gone, b, "c\n")
	}
}
