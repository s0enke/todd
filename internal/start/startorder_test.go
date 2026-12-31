package start

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// ordered is scripted with a package that has a hash of its imports and an
// order of initialization.
type ordered struct {
	scripted
	hash string
}

func (ordered) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}}, nil
}

func (l ordered) ParseImportEdges([]byte) (map[string]string, error) {
	return map[string]string{".": l.hash}, nil
}

func (ordered) InitOrderCommand(string) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "dep"}}
}

func (ordered) ParseInitOrder(stdout []byte) ([]string, error) {
	return strings.Fields(string(stdout)), nil
}

// The map beside the record of a start has the hash of the imports and the
// order of initialization that the refresh of its own run found (#2233): a
// proven map takes them from there.
func TestBeforeSavesTheOrderOfItsOwnRun(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	l := ordered{scripted{script: "echo ran calc.toy 2; echo pass test_add"}, "1"}
	_, first, _ := Before(repo, l, c, root)
	if err := os.WriteFile(filepath.Join(root, "calc.toy"), []byte(sub), 0o644); err != nil {
		t.Fatal(err)
	}
	l.hash = "2"

	_, second, problem := Before(repo, l, c, root)

	got, _ := covcache.Read[covermap.Cache](root, "last-green-map.json")
	wantEdges, wantOrders := map[string]string{".": "2"}, map[string][]string{".": {"dep"}}
	if !first || !second || problem != "" || !reflect.DeepEqual(got.Edges, wantEdges) || !reflect.DeepEqual(got.Orders, wantOrders) {
		t.Errorf("started %v and %v (%q), edges %v, orders %v; want two starts and %v, %v", first, second, problem, got.Edges, got.Orders, wantEdges, wantOrders)
	}
}
