package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The map a removal's end writes marks the test packages of its own tree
// (#1684): the old map's marks are no source.
func TestRemovalEndedRunMarksTheTreesTestPackages(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, last, moved := feeStarted(t)
	last.TestPackages = []string{"helper"} // the old map's: the tree has no dir helper
	if err := covcache.Write(root, mapFile, last); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "tool", "tool.toy"), "#toy:testing\ntool() {\n\techo 1\n}\n")
	repo := feeRepo(t, root)
	repo.Paths = append(repo.Paths, "tool/tool.toy")

	RemovalEndedRun(repo, toy.Toy{}, runner.LoadConfig(), root, "fee_test.toy", feeEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved, map[string]string{"fee.toy": feeRemoved})

	saved, _ := covcache.Read[covermap.Taken](root, mapFile)
	if slices.Contains(saved.TestPackages, "helper") || !slices.Contains(saved.TestPackages, "tool") {
		t.Errorf("map's test packages %v, want the tree's: tool, not helper", saved.TestPackages)
	}
}
