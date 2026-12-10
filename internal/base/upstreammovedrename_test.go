package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A file upstream renamed is delivered under both names: the old one is
// gone from the new base and from disk alike (#1254).
func TestUpstreamMovedRename(t *testing.T) {
	origin := fixture.Committed(t, map[string]string{"old.go": "package a\n\nvar A = 1\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, origin, "clone", "-q", origin, clone)
	r := Record{Base: gitIn(t, clone, "rev-parse", "HEAD")}
	gitIn(t, origin, "mv", "old.go", "new.go")
	gitIn(t, origin, "commit", "-q", "-m", "rename")
	gitIn(t, clone, "pull", "-q", "--ff-only")

	_, files := r.UpstreamMoved(clone)

	if want := []string{"new.go", "old.go"}; !reflect.DeepEqual(files, want) {
		t.Errorf("UpstreamMoved files %v, want %v", files, want)
	}
}
