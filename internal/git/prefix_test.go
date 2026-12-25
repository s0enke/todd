package git

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Prefix is root's path in its repo, as git rev-parse --show-prefix gives
// it: with a trailing slash and newline; only the newline at the repo's top.
func TestPrefixIsRootsPathInTheRepo(t *testing.T) {
	top := fixture.Committed(t, map[string]string{"sub/dir/a.txt": "a\n"})

	if got := string(Prefix(filepath.Join(top, "sub", "dir"))); got != "sub/dir/\n" {
		t.Errorf("in sub/dir: got %q, want %q", got, "sub/dir/\n")
	}
	if got := strings.TrimSpace(string(Prefix(top))); got != "" {
		t.Errorf("at the top: got %q, want none", got)
	}
}
