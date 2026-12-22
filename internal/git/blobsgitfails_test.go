package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A git that fails gives no blob, even one it printed before it failed:
// a failed batch can't be told from a cut short one (roborev 2083).
func TestBlobsWhenGitFails(t *testing.T) {
	bin := t.TempDir()
	fixture.WriteFile(t, filepath.Join(bin, "git"), "#!/bin/sh\ncat >/dev/null\nprintf '1 blob 1\\nx\\n'\nexit 1\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if got := (Adapter{}).Blobs(t.TempDir(), "HEAD", []string{"a"}); len(got) != 0 {
		t.Errorf("got %q, want none", got)
	}
}
