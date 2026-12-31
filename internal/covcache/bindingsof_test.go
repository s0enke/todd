package covcache

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The bindings of a tree are those of the kept map of the same files and the
// same environment, also if a newer map is kept (#2234). The map of another
// tree gives none, and neither does a map without bindings.
func TestBindingsOf(t *testing.T) {
	kept := treeOf("a")
	kept.Tree.Environment = "go1"
	kept.Tree.Bindings = lang.Bindings{"calc.go": {"Do": {{Name: "x.F", Path: "m/x"}}}}
	newer := treeOf("newer")
	newer.Tree.Environment = "go1"
	other, moved := kept.Tree, kept.Tree
	other.Files = map[string]string{"calc.go": "b"}
	moved.Environment = "go2"
	for _, c := range []struct {
		name string
		now  covermap.Tree
		want lang.Bindings
	}{
		{"the tree", kept.Tree, kept.Tree.Bindings},
		{"another file", other, nil},
		{"another environment", moved, nil},
		{"a map without bindings", newer.Tree, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root := t.TempDir()
			for _, m := range []covermap.Cache{kept, newer} {
				if err := Save(root, m); err != nil {
					t.Fatal(err)
				}
			}
			now := c.now
			now.Bindings = nil // a scan gives none

			if got := BindingsOf(root, now); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
