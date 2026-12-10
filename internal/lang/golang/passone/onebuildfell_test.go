package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// oneBuildFell is oneBuild with the kind of each mutant that fell back
// (#1165): the planner's reason for one it could not switch (here a
// package-level const), and "no overlay replace" for one whose overlay
// replaces no file, so it never reached the planner.
func TestOneBuildFell(t *testing.T) {
	dir := t.TempDir()
	orig := "package calc\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nconst Max = 100\n"
	files := map[string]string{
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Sign(n int) int {\n\tif n >= 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nconst Max = 100\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nconst Max = 101\n",
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/overlays/3.json": `{"Replace":{}}`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	fell, failed := oneBuildFell(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}}, func(string, string) string { return "" })

	want := map[int]fallbackKind{2: "constant context", 3: "no overlay replace"}
	if failed || !maps.Equal(fell, want) {
		t.Errorf("got %v (failed %v), want %v", fell, failed, want)
	}
}
