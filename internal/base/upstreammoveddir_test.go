package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A changed path that is a directory on disk, as a submodule is, hides no
// delivered file after it: git cannot hash it (#1254, roborev 614).
func TestUpstreamMovedPastDirectory(t *testing.T) {
	origin := fixture.Committed(t, map[string]string{"a": "x\n", "b.go": "package b\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	fixture.Git(t, origin, "clone", "-q", origin, clone)
	r := Record{Base: fixture.Git(t, clone, "rev-parse", "HEAD")}
	fixture.WriteFile(t, filepath.Join(origin, "a"), "y\n")
	fixture.WriteFile(t, filepath.Join(origin, "b.go"), "package b\n\nvar B = 1\n")
	fixture.Git(t, origin, "commit", "-q", "-am", "upstream")
	fixture.Git(t, clone, "pull", "-q", "--ff-only")
	if err := os.Remove(filepath.Join(clone, "a")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(clone, "a", "f"), "z\n")

	if _, files := r.UpstreamMoved(clone); !reflect.DeepEqual(files, []string{"b.go"}) {
		t.Errorf("UpstreamMoved files %v, want [b.go]", files)
	}
}
