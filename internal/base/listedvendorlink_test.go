package base

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A vendor folder that is a link to one is no directory to skip: the walk
// still lists the files beside it (#1213).
func TestListedWithoutGitVendorLink(t *testing.T) {
	root, deps := t.TempDir(), t.TempDir()
	fixture.WriteFile(t, filepath.Join(deps, "x.php"), "<?php\n")
	if err := os.Symlink(deps, filepath.Join(root, "vendor")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "zeta.toy"), add)

	if got := listed(toddignore.VCS, root, runner.VendorOf(fixture.Vendoring{})...); !slices.Equal(got, []string{"zeta.toy"}) {
		t.Errorf("got %v, want zeta.toy", got)
	}
}
