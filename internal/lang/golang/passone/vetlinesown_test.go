package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Full go vet runs analyzers go test's vet leaves out, like copylocks, so
// it can flag a file no mutant switched (#1272); vetFindings names only the
// switched files, as no arm is in the others. A //line directive without a
// column, as goyacc writes, gives such a finding a posn without one
// (roborev 668), which vetFindings skips the same way.
func TestVetLinesOwnFile(t *testing.T) {
	for _, c := range []struct{ name, own string }{
		{"copylocks", "package calc\n\nimport \"sync\"\n\nfunc Hold(m sync.Mutex) {}\n"},
		{"line directive", "package calc\n\nimport \"sync\"\n\n//line gen.y:10\nfunc Hold(m sync.Mutex) {}\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			sw := filepath.Join(dir, ".todd-passone", "sw_calc_calc.go")
			overlay := filepath.Join(dir, ".todd-passone", "sw_overlay.json")
			files := map[string]string{
				filepath.Join(dir, "go.mod"):       "module example.com/m\n\ngo 1.21\n",
				filepath.Join(dir, "calc/calc.go"): "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
				filepath.Join(dir, "calc/own.go"):  c.own,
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
		})
	}
}
