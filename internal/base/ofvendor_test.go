package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Without a repository, T0 leaves out the adapter's vendor folder, as the
// shadow copy does (#1213).
func TestOfWithoutRepositoryLeavesOutVendor(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x.php"), "<?php\n")

	t0, _ := Of(vcstest.Memory{T: t, Top: root, NoRepo: true}, fixture.Vendoring{Language: toy.Toy{}}, root).(Record)
	if _, ok := t0.Files["vendor/x.php"]; ok || t0.Files["calc.toy"] == "" {
		t.Errorf("T0 files %v; want calc.toy without vendor/x.php", t0.Files)
	}
}
