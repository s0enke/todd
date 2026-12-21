package git

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A relative TMPDIR names a temp file under the working directory, which
// git, run in root, must still find (roborev 2347).
func TestAdapterIgnoredByRelativeTempDir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})
	t.Chdir(t.TempDir())
	if err := os.Mkdir("tmp", 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", "tmp")
	if got := (Adapter{}).IgnoredBy(root, "calc.go\n"); !got["calc.go"] {
		t.Errorf("got %v, want calc.go", got)
	}
}

// The adapter closes the temp file it writes: a query leaves no file
// descriptor open (roborev 2344).
func TestAdapterIgnoredByClosesTempFile(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})
	before, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		(Adapter{}).IgnoredBy(root, "calc.go\n")
	}
	if after, err := os.ReadDir("/dev/fd"); err != nil || len(after) != len(before) {
		t.Errorf("open descriptors: %d before, %d after five queries (%v)", len(before), len(after), err)
	}
}
