package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// vetFindings gives each finding's line with the analyzer vet's JSON keys
// it by (#1276), so todd counts the findings per analyzer: here the switched
// file's || -> && arm, which the bools analyzer flags.
func TestVetFindings(t *testing.T) {
	dir := t.TempDir()
	sw := filepath.Join(dir, ".todd-passone", "sw_calc_calc.go")
	overlay := filepath.Join(dir, ".todd-passone", "sw_overlay.json")
	files := map[string]string{
		filepath.Join(dir, "go.mod"):       "module example.com/m\n\ngo 1.21\n",
		filepath.Join(dir, "calc/calc.go"): "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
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

	got := vetFindings("calc", overlay)

	want := map[string][]vetFinding{sw: {{line: 4, analyzer: "bools"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
