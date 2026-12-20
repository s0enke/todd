package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// Where git fails, the walk leaves out the adapter's vendor folder, as the
// shadow copy does (runner.VendorOf, #1213).
func TestListedWithoutGitLeavesOutVendor(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x.php"), "<?php\n")

	if got := listed(toddignore.VCS, root, runner.VendorOf(fixture.Vendoring{})...); !slices.Equal(got, []string{"calc.toy"}) {
		t.Errorf("got %v, want calc.toy alone", got)
	}
}
