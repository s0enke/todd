package toy

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Toy names a test file's dir as its package (#1917), with no command: it
// reads no tree, so a file no build compiles has one too.
func TestTestFilePackages(t *testing.T) {
	p, ok := any(Toy{}).(lang.TestFilePackager)
	if !ok {
		t.Fatal("toy is no lang.TestFilePackager")
	}
	files := []string{"calc_test.toy", "geo/geo_test.toy", "geo/flat/flat_test.toy"}

	if argv := p.TestFilePackagesCommand(files); argv != nil {
		t.Errorf("command %q, want none", argv)
	}
	got, err := p.ParseTestFilePackages(files, nil)

	want := map[string]string{"calc_test.toy": ".", "geo/geo_test.toy": "geo", "geo/flat/flat_test.toy": "geo/flat"}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("packages %v, %v; want %v", got, err, want)
	}
}
