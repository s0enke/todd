package golang

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The adapter gives back the dirs WithTestPackages set (#1684), so that a
// check's decided test packages reach the test ids' shapes (Q93).
func TestTestPackagesAreTheDirsSet(t *testing.T) {
	p, ok := Go{}.WithTestPackages([]string{"lt", "vcstest"}).(lang.TestPackaged)
	if !ok {
		t.Fatal("Go is no lang.TestPackaged")
	}
	if got, want := p.TestPackages(), []string{"lt", "vcstest"}; !reflect.DeepEqual(got, want) {
		t.Errorf("TestPackages() = %v, want %v", got, want)
	}
}
