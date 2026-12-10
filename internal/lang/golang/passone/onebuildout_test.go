package main

import (
	"os"
	"path/filepath"
	"testing"
)

// oneBuildOut returns the one build's own output (#1266): a failed build's
// diagnostics, so run can report why the whole package fell back.
func TestOneBuildOut(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"calc/calc.go":                  "package calc\n\nfunc Pos(n int) bool { return n > 0 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Pos(n int) bool { return n >= 0 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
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

	fell, out := oneBuildOut(dir, "calc", []mutant{{N: 1, ID: "a"}}, func(string, string) string { return "# calc\nsw.go:3:2: undefined: x\n" })

	if len(fell) != 0 || out != "# calc\nsw.go:3:2: undefined: x\n" {
		t.Errorf("got fell %v, output %q; want none and the build's output", fell, out)
	}
}
