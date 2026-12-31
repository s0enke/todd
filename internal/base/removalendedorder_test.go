package base

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// edgedToy is toy with a hash of the imports and an order of initialization.
type edgedToy struct{ toy.Toy }

func (edgedToy) ParseImportEdges([]byte) (map[string]string, error) {
	return map[string]string{".": "now"}, nil
}

func (edgedToy) InitOrderCommand(string) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (edgedToy) ParseInitOrder([]byte) ([]string, error) { return []string{"other"}, nil }

// The map that the end of a removal writes has the hash of the imports and the
// order of initialization of a package only if the tree still has that hash
// (#2233): the results of a package with another hash can be of another order.
func TestRemovalEndedRunDropsTheOrderOfAnotherHash(t *testing.T) {
	for _, c := range []struct {
		hash   string // on the last green's map
		edges  map[string]string
		orders map[string][]string
	}{
		{"now", map[string]string{".": "now"}, map[string][]string{".": {"dep"}}},
		{"before", nil, nil},
	} {
		t.Run(c.hash, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root, last, moved := feeStarted(t)
			config := runner.LoadConfig()
			last.Tree.Environment = runner.MapEnvironment(edgedToy{}, config, root) // not empty with a TODD_EXEC
			last.Edges, last.Orders = map[string]string{".": c.hash}, map[string][]string{".": {"dep"}}
			if err := runwire.Kept.SaveLastGreen(root, last); err != nil {
				t.Fatal(err)
			}

			RemovalEndedRun(runwire.Kept, feeRepo(t, root), edgedToy{}, config, root, "fee_test.toy", feeEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved, map[string]string{"fee.toy": feeRemoved})

			saved, _ := feeEnded(t, root)
			if reflect.DeepEqual(saved.Map, last.Map) {
				t.Fatal("the removal's end wrote no map")
			}
			if !maps.Equal(saved.Edges, c.edges) || len(saved.Orders) != len(c.orders) || !reflect.DeepEqual(saved.Orders["."], c.orders["."]) {
				t.Errorf("edges %v and orders %v, want %v and %v", saved.Edges, saved.Orders, c.edges, c.orders)
			}
		})
	}
}
