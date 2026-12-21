package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// brokenLister is grepLister whose listing fails on a tree with a file
// that holds "broken".
type brokenLister struct{ grepLister }

func (b brokenLister) DepsCommand() []string {
	return []string{"sh", "-c", `echo >> "$0"; grep -q broken -- * && exit 1; grep -l built -- * || true`, b.log}
}

// A listing before the edit that fails is unknown (#1410): today's path,
// though the one with the edit says the file is not built.
func TestTestNotBuiltBeforeUnknown(t *testing.T) {
	root := t.TempDir()
	log := filepath.Join(t.TempDir(), "listings")
	if err := os.WriteFile(filepath.Join(root, "e2e_test.x"), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := testNotBuilt(toddignore.VCS, brokenLister{grepLister{log: log}}, runner.Config{TestTimeout: time.Minute}, root, "e2e_test.x", "tagged")

	b, _ := os.ReadFile(log)
	if listings := strings.Count(string(b), "\n"); got || listings != 2 {
		t.Errorf("testNotBuilt = %v after %d listings, want false after 2", got, listings)
	}
}
