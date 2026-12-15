package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// vetFindings runs go vet over a package with the one build's overlay
// (#1272); its lines are those vet rejects in each file, here the switched file's
// || -> && arm vet's bools check flags.
func TestVetLines(t *testing.T) {
	dir := t.TempDir()
	const calc = "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n"
	sw := filepath.Join(dir, ".todd-passone", "sw_calc_calc.go")
	overlay := filepath.Join(dir, ".todd-passone", "sw_overlay.json")
	files := map[string]string{
		filepath.Join(dir, "go.mod"):       "module example.com/m\n\ngo 1.21\n",
		filepath.Join(dir, "calc/calc.go"): calc,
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

	got := func() map[string][]int {
		lines := map[string][]int{}
		for file, found := range vetFindings("calc", overlay) {
			for _, f := range found {
				lines[file] = append(lines[file], f.line)
			}
		}
		return lines
	}()

	want := map[string][]int{sw: {4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
