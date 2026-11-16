package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Go lists build deps apart, so a package that links another only through
// its tests does not rerun the units that ran its code (#716).
func TestGoListsBuildDeps(t *testing.T) {
	if _, ok := lang.Language(Go{}).(lang.BuildDeps); !ok {
		t.Error("Go is no lang.BuildDeps")
	}
}
