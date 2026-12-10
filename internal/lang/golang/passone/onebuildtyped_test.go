package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// oneBuildFell switches a non-boolean expression site with its go/types type
// (#1105), typing the mutated file's own package. A package go list cannot
// list (here: no go.mod) has no types, and the site falls back as before.
func TestOneBuildFellTyped(t *testing.T) {
	orig := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	for _, tc := range []struct {
		name  string
		goMod bool
		want  map[int]fallbackKind
	}{
		{"a listed package switches the site", true, map[int]fallbackKind{}},
		{"an unlisted package falls it back", false, map[int]fallbackKind{1: "non-boolean expression"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{
				"calc/calc.go":                  orig,
				".todd-passone/overlays/1.go":   strings.Replace(orig, "a + b", "a - b", 1),
				".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
			}
			if tc.goMod {
				files["go.mod"] = "module example.com/calc\n\ngo 1.25\n"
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

			fell, _ := oneBuildFell(dir, "calc", []mutant{{N: 1, ID: "a"}}, func(string, string) string { return "" })

			if !maps.Equal(fell, tc.want) {
				t.Errorf("fell = %v, want %v", fell, tc.want)
			}
		})
	}
}
