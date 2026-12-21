package corpus

import (
	"path/filepath"
	"reflect"
	"testing"
)

// A step's change may remove its file (#1684): a Bash call that removes
// files.
func TestFixtureRemove(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"f.yaml": "base: b\nsteps:\n  - {file: a, remove: true, more: {file: b, remove: true}}\n"})

	var fx Fixture
	err := ReadYAML(filepath.Join(dir, "f.yaml"), &fx)

	want := []Change{{File: "a", Remove: true, More: &Change{File: "b", Remove: true}}}
	if err != nil || !reflect.DeepEqual(fx.Steps, want) {
		t.Errorf("steps %+v (%v), want %+v", fx.Steps, err, want)
	}
}
