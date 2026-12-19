package corpus

import (
	"path/filepath"
	"reflect"
	"testing"
)

// A bash step's next file comes under more (#1545): one Bash call that
// changes several files.
func TestFixtureMore(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"f.yaml": "base: b\nsteps:\n  - {file: a, write: x, more: {file: b, append: y}}\n"})

	var fx Fixture
	err := ReadYAML(filepath.Join(dir, "f.yaml"), &fx)

	want := []Change{{File: "a", Write: "x", More: &Change{File: "b", Append: "y"}}}
	if err != nil || !reflect.DeepEqual(fx.Steps, want) {
		t.Errorf("steps %+v (%v), want %+v", fx.Steps, err, want)
	}
}
