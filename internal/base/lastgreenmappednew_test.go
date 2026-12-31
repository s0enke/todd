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

// A code file new since the last green is not in the last green's tree
// (#1579, #1624).
func TestLastGreenMappedLeavesOutACodeFileNewSince(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	fixture.WriteFile(t, filepath.Join(root, "new.toy"), "new\n")
	repo.Paths = append(repo.Paths, "new.toy")

	problem := LastGreenMapped(runwire.Kept, repo, depsOf{argv: []string{"sh", "-c", "cat new.toy || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"none\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, no new.toy", problem, m.Deps)
	}
}
