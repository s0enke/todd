package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Without a repository, the skip base leaves out the adapter's vendor folder,
// as the shadow copy does (#1213).
func TestSkippedWithoutRepositoryLeavesOutVendor(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x.php"), "<?php\n")

	if err := Skipped(vcstest.Memory{T: t, Top: root, NoRepo: true}, fixture.Vendoring{Language: toy.Toy{}}, root); err != nil {
		t.Fatal(err)
	}
	r, _ := SkipBase(root)
	if _, ok := r.Files["vendor/x.php"]; ok || r.Files["calc.toy"] == "" {
		t.Errorf("skip base files %v; want calc.toy without vendor/x.php", r.Files)
	}
}
