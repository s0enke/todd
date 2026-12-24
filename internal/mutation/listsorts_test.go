package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// toldListing is a preparing that keeps the functions its last listing is of.
type toldListing struct {
	preparing
	funcs *[]string
}

func (l toldListing) MutantList(dir string, funcs []string) ([]string, string) {
	*l.funcs = slices.Clone(funcs)
	return l.preparing.MutantList(dir, funcs)
}

// A listing of the same functions in another order is the same command, so
// its stored report counts for both (#347).
func TestListSortsItsFunctions(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	var got []string
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "exit 3"}

	_, problem := List(git.Adapter{}, toldListing{base, &got}, runner.Config{MutationTimeout: time.Minute}, root, nil, ".", []string{"B", "A"})

	if problem != "" || !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("listed functions %q, problem %q; want A before B", got, problem)
	}
}
