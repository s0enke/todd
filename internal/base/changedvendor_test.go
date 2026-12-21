package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// Without a repository, a change since T0 leaves out the adapter's vendor
// folder, as T0 does (#1213, roborev 640): a composer update is no change.
func TestChangedWithoutRepositoryLeavesOutVendor(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x.php"), "<?php\n")

	b := Of(toddignore.VCS, fixture.Vendoring{Language: toy.Toy{}}, root)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x.php"), "<?php // updated\n")

	if got := b.ChangedBy(toddignore.VCS, root); len(got) != 0 {
		t.Errorf("changed %v; want none", got)
	}
}
