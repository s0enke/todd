package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The vet views type-check a package once per pass (#1259, roborev 686):
// the one build of two mutated files of calc compiles, its views follow,
// and calc is typed once for both.
func TestOneBuildViewedTypesAPackageOnce(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"calc/a.go":                     "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc/b.go":                     "package calc\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Add(a, b int) int {\n\treturn a - b\n}\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/a.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Sub(a, b int) int {\n\treturn a + b\n}\n",
		".todd-passone/overlays/2.json": `{"Replace":{"calc/b.go":".todd-passone/overlays/2.go"}}`,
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
	checks := map[string]int{}
	typeOf := func(_, pkg string) (*typed, error) {
		checks[pkg]++
		return nil, errors.New("not listed")
	}
	vet := func(string) map[string][]int { return nil }

	oneBuildViewedTyped(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, func(string, string) string { return "" }, vet, typeOf)

	if checks["calc"] != 1 {
		t.Errorf("calc typed %d times, want once", checks["calc"])
	}
}
