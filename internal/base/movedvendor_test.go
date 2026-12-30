package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Without a repository, the record a green step writes leaves out the
// adapter's vendor folder, as the shadow copy does (#1213).
func TestMovedWithoutRepositoryLeavesOutVendor(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x.php"), "<?php\n")

	moved(vcstest.Memory{T: t, Top: root, NoRepo: true}, fixture.Vendoring{Language: toy.Toy{}}, runner.Config{}, root, "calc.toy", add, judge.Verdict{Verdict: "allow", After: lang.Green.String()}, true)

	r, _ := Load(root)
	if _, ok := r.Files["vendor/x.php"]; ok || r.Files["calc.toy"] == "" {
		t.Errorf("record files %v; want calc.toy without vendor/x.php", r.Files)
	}
}
