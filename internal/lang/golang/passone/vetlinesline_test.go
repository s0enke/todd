package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A //line directive without a column, as goyacc writes, gives vet a posn
// without one (#1272, roborev 668); vetLines skips it with the rest of the
// files no mutant switched.
func TestVetLinesLineDirective(t *testing.T) {
	dir := t.TempDir()
	sw := filepath.Join(dir, ".todd-passone", "sw_calc_calc.go")
	overlay := filepath.Join(dir, ".todd-passone", "sw_overlay.json")
	files := map[string]string{
		filepath.Join(dir, "go.mod"):       "module example.com/m\n\ngo 1.21\n",
		filepath.Join(dir, "calc/calc.go"): "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
		filepath.Join(dir, "calc/gen.go"):  "package calc\n\nimport \"sync\"\n\n//line gen.y:10\nfunc Hold(m sync.Mutex) {}\n",
		sw:                                 "package calc\n\nfunc Either(a int) bool {\n\treturn a == 1 && a == 2\n}\n",
		overlay:                            `{"Replace":{"` + filepath.Join(dir, "calc", "calc.go") + `":"` + sw + `"}}`,
	}
	for p, content := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	got := vetLines("calc", overlay)

	want := map[string][]int{sw: {4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
