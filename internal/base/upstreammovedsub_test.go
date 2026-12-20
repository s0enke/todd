package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// In a project that is a subdirectory of its repo, the files upstream
// delivered are named from the project's root, as the record's are, and
// only its own count (#1254).
func TestUpstreamMovedSubdirectory(t *testing.T) {
	origin := fixture.Committed(t, map[string]string{"sub/a.go": "package a\n", "top.go": "package top\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	fixture.Git(t, origin, "clone", "-q", origin, clone)
	r := Record{Base: fixture.Git(t, clone, "rev-parse", "HEAD")}
	fixture.WriteFile(t, filepath.Join(origin, "sub", "a.go"), "package a\n\nvar A = 1\n")
	fixture.WriteFile(t, filepath.Join(origin, "top.go"), "package top\n\nvar T = 1\n")
	fixture.Git(t, origin, "commit", "-q", "-am", "upstream")
	fixture.Git(t, clone, "pull", "-q", "--ff-only")

	_, files := r.UpstreamMoved(filepath.Join(clone, "sub"))

	if want := []string{"a.go"}; !reflect.DeepEqual(files, want) {
		t.Errorf("UpstreamMoved files %v, want %v", files, want)
	}
}
