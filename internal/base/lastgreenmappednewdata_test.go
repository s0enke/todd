package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A file that is no code and new since the last green is not in the last
// green's tree either, as the copy (Tree) and UnitsAtBase leave it out
// (roborev 2077).
func TestLastGreenMappedLeavesOutADataFileNewSince(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	fixture.WriteFile(t, filepath.Join(root, "new.txt"), "new\n")
	repo.Paths = append(repo.Paths, "new.txt")

	problem := LastGreenMapped(runwire.Kept, repo, depsOf{argv: []string{"sh", "-c", "cat new.txt || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"none\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, no new.txt", problem, m.Deps)
	}
}
