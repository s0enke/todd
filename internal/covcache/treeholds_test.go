package covcache

import (
	"github.com/s0enke/todd/internal/covermap"
	"testing"
)

// A tree holds a file's version by its content (#1331): another content or
// a file it does not have is none, an empty one included.
func TestTreeHolds(t *testing.T) {
	tree := covermap.Tree{Files: map[string]string{"calc.toy": covermap.FileHash([]byte("add")), "empty.toy": covermap.FileHash(nil)}}
	for _, tc := range []struct {
		file, content string
		want          bool
	}{
		{"calc.toy", "add", true},
		{"calc.toy", "sub", false},
		{"empty.toy", "", true},
		{"new.toy", "", false},
	} {
		if got := tree.Holds(tc.file, []byte(tc.content)); got != tc.want {
			t.Errorf("Holds(%q, %q) = %v, want %v", tc.file, tc.content, got, tc.want)
		}
	}
}
