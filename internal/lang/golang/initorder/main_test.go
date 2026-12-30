package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// module writes files as the module m into a new directory and makes it the
// working directory.
func module(t *testing.T, files map[string]string) {
	t.Helper()
	dir := t.TempDir()
	files = maps.Clone(files)
	files["go.mod"] = "module m\n\ngo 1.24\n"
	for name, src := range files {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
}

// ord is the fixture of #2230: the tests of ord/p see the order in which ord/a
// and ord/b initialize. Its test fails, so a helper that runs the binary has no
// order.
var ord = map[string]string{
	"ord/reg/reg.go":  "package reg\n\nvar Names []string\n",
	"ord/a/a.go":      "package a\n\nimport \"m/ord/reg\"\n\nfunc init() { reg.Names = append(reg.Names, \"a\") }\n",
	"ord/b/b.go":      "package b\n\nimport \"m/ord/reg\"\n\nfunc init() { reg.Names = append(reg.Names, \"b\") }\n",
	"ord/p/p.go":      "package p\n\nimport (\n\t_ \"m/ord/a\"\n\t_ \"m/ord/b\"\n)\n",
	"ord/p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { t.Fatal(\"it runs\") }\n",
}

// own are the packages of the module m in paths.
func own(paths []string) []string {
	return slices.DeleteFunc(slices.Clone(paths), func(p string) bool { return !strings.HasPrefix(p, "m/") })
}

// A new import in ord/a changes the order of ord/a and ord/b in the test
// binary of ord/p (#2230).
func TestOrderSwapsWithAnImport(t *testing.T) {
	module(t, ord)
	before, err := order("m/ord/p")
	if want := []string{"m/ord/a", "m/ord/b"}; err != nil || !slices.Equal(own(before), want) {
		t.Errorf("before: got %q (%v), want %q", before, err, want)
	}

	after := maps.Clone(ord)
	after["ord/a/a.go"] = strings.Replace(ord["ord/a/a.go"], "import ", "import _ \"m/ord/b\"\nimport ", 1)
	module(t, after)
	got, err := order("m/ord/p")
	if want := []string{"m/ord/b", "m/ord/a"}; err != nil || !slices.Equal(own(got), want) {
		t.Errorf("after: got %q (%v), want %q", got, err, want)
	}
}
