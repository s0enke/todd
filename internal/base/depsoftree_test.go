package base

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// listsWhile is toy whose dependency command runs script first, as somebody
// who writes files while the command runs.
type listsWhile struct {
	toy.Toy
	script string
}

func (l listsWhile) DepsCommand() []string {
	return []string{"sh", "-c", l.script}
}

func (listsWhile) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{"p": {"q"}}, nil
}

// A listing of the deps during which the tree changed may be of another tree
// than the one that the check read: the map keeps no deps of it, and a reader
// lists again (Q157, #1684).
func TestDepsOfATreeThatChangedAreNotKept(t *testing.T) {
	for _, changes := range []bool{false, true} {
		root, repo, disk := startRepo(t)
		c := runner.LoadConfig()
		c.Read, c.Until = disk, time.Now().Add(time.Hour)
		l := listsWhile{script: "true"}
		if changes {
			l.script = "echo changed >> '" + filepath.Join(root, "calc.toy") + "'"
		}
		own := mapWith("test_own", add)

		saved := SaveStart(repo, l, c, root, disk, &own)

		if m, ok := cachedir.Read[covermap.Taken](root, mapFile); !saved || !ok || (m.Deps == nil) != changes {
			t.Errorf("the tree changes: %v: saved %v, map %v (%v); want the map, with deps only of an unchanged tree", changes, saved, m, ok)
		}
	}
}
