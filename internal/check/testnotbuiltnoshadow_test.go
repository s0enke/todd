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

// A tree todd can't copy with the edit has no listing (#1410): unknown,
// today's path.
func TestTestNotBuiltNoShadow(t *testing.T) {
	root := t.TempDir()
	log := filepath.Join(t.TempDir(), "listings")
	if err := os.WriteFile(filepath.Join(root, "dir"), []byte("a file"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := testNotBuilt(toddignore.VCS, grepLister{log: log}, runner.Config{TestTimeout: time.Minute}, root, "dir/e2e_test.x", "tagged")

	b, _ := os.ReadFile(log)
	if listings := strings.Count(string(b), "\n"); got || listings != 0 {
		t.Errorf("testNotBuilt = %v after %d listings, want false after 0", got, listings)
	}
}
