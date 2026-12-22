package git

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A changed path that is a directory on disk, as a submodule is, hides no
// delivered file after it: git cannot hash it (#1254, roborev 614).
func TestDeliveredPastDirectory(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a": "x\n", "b.go": "package b\n"})
	from := fixture.Git(t, root, "rev-parse", "HEAD")
	fixture.WriteFile(t, filepath.Join(root, "a"), "y\n")
	fixture.WriteFile(t, filepath.Join(root, "b.go"), "package b\n\nvar B = 1\n")
	fixture.Git(t, root, "commit", "-q", "-am", "upstream")
	to := fixture.Git(t, root, "rev-parse", "HEAD")
	if err := os.Remove(filepath.Join(root, "a")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a", "f"), "z\n")

	if files := (Adapter{}).Delivered(root, from, to); !reflect.DeepEqual(files, []string{"b.go"}) {
		t.Errorf("Delivered files %v, want [b.go]", files)
	}
}
