package bracket

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/gittest"
)

// AtHead compares the bytes (roborev 1774): a filter in .gitattributes that
// makes other content hash as HEAD's blob does not make it equal, and in a
// project below the repo top the path is the project's.
func TestAtHeadComparesTheRawBytes(t *testing.T) {
	ident := gittest.Repo(t, map[string]string{".gitattributes": "a.go ident\n", "a.go": "package a\n\nconst id = \"$Id$\"\n"})
	nested := gittest.Repo(t, map[string]string{"a.go": "package top\n", "p/a.go": "package p\n"})

	for _, c := range []struct {
		name, root, content string
		want                bool
	}{
		{"content an ident filter folds into HEAD's", ident, "package a\n\nconst id = \"$Id: x $\"\n", false},
		{"HEAD's bytes beside an ident filter", ident, "package a\n\nconst id = \"$Id$\"\n", true},
		{"the project's file", filepath.Join(nested, "p"), "package p\n", true},
		{"the repo top's file", filepath.Join(nested, "p"), "package top\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := git.AtHead(c.root, "a.go", []byte(c.content)); got != c.want {
				t.Errorf("AtHead = %v, want %v", got, c.want)
			}
		})
	}
}
