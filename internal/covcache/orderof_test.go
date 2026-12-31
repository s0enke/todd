package covcache

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
)

// The hashes and the orders are those of a kept map of the same files and the
// same environment (#2233). The nearest map of another tree gives none.
func TestOrderOf(t *testing.T) {
	kept := treeOf("a")
	kept.Tree.Environment = "go1"
	kept.Edges, kept.Orders = map[string]string{"p": "1"}, map[string][]string{"p": {"dep"}}
	other, moved := kept.Tree, kept.Tree
	other.Files = map[string]string{"calc.go": "b"}
	moved.Environment = "go2"
	for _, c := range []struct {
		name   string
		now    covermap.Tree
		edges  map[string]string
		orders map[string][]string
	}{
		{"the tree", kept.Tree, kept.Edges, kept.Orders},
		{"another file", other, nil, nil},
		{"another environment", moved, nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root := t.TempDir()
			if err := Save(root, kept); err != nil {
				t.Fatal(err)
			}

			edges, orders := OrderOf(root, c.now)

			if !reflect.DeepEqual(edges, c.edges) || !reflect.DeepEqual(orders, c.orders) {
				t.Errorf("got %v and %v, want %v and %v", edges, orders, c.edges, c.orders)
			}
		})
	}
}
