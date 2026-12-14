package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The one build type-checks a package once, not once per mutated file of it
// (#1259): two files of calc are mutated, and calc is typed once.
func TestOneBuildTypesAPackageOnce(t *testing.T) {
	dir := t.TempDir()
	a := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	b := "package calc\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	files := map[string]string{
		"calc/a.go":                     a,
		"calc/b.go":                     b,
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

	oneBuildTyped(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, func(string, string) string { return "" }, typeOf)

	if checks["calc"] != 1 {
		t.Errorf("calc typed %d times, want once", checks["calc"])
	}
}
