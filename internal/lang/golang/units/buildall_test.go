package main

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The test binaries of packages build at once (#986). No build sees another
// package's test files as code: here that would be an import cycle, and the
// builds as they are, the way out, show no lines of a test file. The tree is
// as before afterwards.
func TestBuildAllBuildsEachPackageAsCodeAlone(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a.go":      "package a\n\nfunc A() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/b\"\n)\n\nfunc TestA(t *testing.T) {\n\tif sum(b.B()) != 3 {\n\t\tt.Fatal()\n\t}\n}\n\nfunc sum(n int) int { return n + A() }\n",
		// Stays a test file, in the package of the code beside it: zero is
		// there as code.
		"a/example_test.go": "package a_test\n\nfunc ExampleA() {\n\tprintln(zero())\n\t// Output:\n}\n",
		"a/zero_test.go":    "package a_test\n\nfunc zero() int { return 0 }\n",
		"b/b.go":            "package b\n\nfunc B() int { return 2 }\n",
		"b/b_test.go":       "package b_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/a\"\n)\n\nfunc TestB(t *testing.T) {\n\tif a.A() != 1 {\n\t\tt.Fatal()\n\t}\n}\n",
		// No test: as code, go test -c writes no binary.
		"c/c.go":      "package c\n",
		"c/c_test.go": "package c\n\nfunc twice(n int) int { return 2 * n }\n",
	})
	t.Chdir(root)
	before := tree(t, root)
	tmp := t.TempDir()
	pkgs := []testPackage{
		{path: "example.com/m/a", dir: filepath.Join(root, "a"), tests: []string{"a_test.go", "example_test.go", "zero_test.go"}, binary: filepath.Join(tmp, "a.test")},
		{path: "example.com/m/b", dir: filepath.Join(root, "b"), tests: []string{"b_test.go"}, binary: filepath.Join(tmp, "b.test")},
		{path: "example.com/m/c", dir: filepath.Join(root, "c"), tests: []string{"c_test.go"}, binary: filepath.Join(tmp, "c.test")},
	}

	if err := buildAll(pkgs, tmp); err != nil {
		t.Fatal(err)
	}

	if after := tree(t, root); !maps.Equal(after, before) {
		t.Errorf("tree %q, want %q as before", after, before)
	}
	dirs := map[string]string{"example.com/m/a": "a", "example.com/m/b": "b"}
	for _, want := range []struct {
		pkg        testPackage
		test, file string
	}{{pkgs[0], "TestA", "a/a_test.go"}, {pkgs[0], "ExampleA", "a/zero_test.go"}, {pkgs[1], "TestB", "b/b_test.go"}} {
		u := &unit{Package: want.pkg.path, Test: want.test, dir: want.pkg.dir, binary: want.pkg.binary}
		if err := ran(u, filepath.Join(tmp, want.test), "1m", dirs); err != nil {
			t.Fatal(err)
		}
		if u.gone || u.Failed || !slices.ContainsFunc(u.Ran, func(b block) bool { return b.File == want.file }) {
			t.Errorf("%s: gone %v, failed %v, ran %v; want lines of %s", want.test, u.gone, u.Failed, u.Ran, want.file)
		}
	}
	if _, err := os.Stat(pkgs[2].binary); err != nil {
		t.Errorf("no binary for a package without tests: %v", err)
	}
}

// A package that does not build either way gives go's output, a test file
// that does not parse goes to go as it is, and the tree is as before.
func TestBuildAllGivesTheErrorOfAPackage(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { undefinedName() }\n",
		"b/b_test.go": "package b\n\nfunc {\n",
	})
	t.Chdir(root)
	before := tree(t, root)
	tmp := t.TempDir()

	err := buildAll([]testPackage{
		{path: "example.com/m/a", dir: filepath.Join(root, "a"), tests: []string{"a_test.go"}, binary: filepath.Join(tmp, "a.test")},
		{path: "example.com/m/b", dir: filepath.Join(root, "b"), tests: []string{"b_test.go"}, binary: filepath.Join(tmp, "b.test")},
	}, tmp)

	if err == nil || !strings.Contains(err.Error(), "undefinedName") || !strings.Contains(err.Error(), "b_test.go") {
		t.Errorf("error %v, want go's output for both packages", err)
	}
	if after := tree(t, root); !maps.Equal(after, before) {
		t.Errorf("tree %q, want %q as before", after, before)
	}
}

// A file of the tree that has the name of an as-code file is not touched: an
// error, and the files added before it are gone.
func TestBuildAllKeepsAFileOfTheTree(t *testing.T) {
	root := t.TempDir()
	test := "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"
	writeFiles(t, root, map[string]string{"a/a_test.go": test, "b/a_test.go": test, "b/zz_todd_test.go": "package a\n"})
	before := tree(t, root)

	err := buildAll([]testPackage{
		{path: "example.com/m/a", dir: filepath.Join(root, "a"), tests: []string{"a_test.go"}},
		{path: "example.com/m/b", dir: filepath.Join(root, "b"), tests: []string{"a_test.go"}},
	}, t.TempDir())

	if pe := (*fs.PathError)(nil); !errors.As(err, &pe) || !errors.Is(pe, fs.ErrExist) {
		t.Errorf("error %v, want one that the file exists", err)
	}
	if after := tree(t, root); !maps.Equal(after, before) {
		t.Errorf("tree %q, want %q as before", after, before)
	}
}

// A test file as code gets a new name, and its own is nil; one that asCode
// keeps has its name. The wrappers get a file, but only if there are any (its
// import would be unused).
func TestAsCodeFiles(t *testing.T) {
	dir := t.TempDir()
	helper := "package calc\n\nfunc twice(n int) int { return 2 * n }\n"
	writeFiles(t, dir, map[string]string{
		"calc_test.go":   "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n",
		"helper_test.go": helper, // no tests: its helper needs coverage too
		"tagged_test.go": "//go:build php\n\npackage calc_test\n\nimport \"testing\"\n\nfunc TestPHP(t *testing.T) {}\n",
		"broken_test.go": "package",
	})
	tagged := "//go:build php\n\npackage calc\n\nimport \"testing\"\n\nfunc TestPHP(t *testing.T) {}\n"

	for _, c := range []struct {
		tests []string
		want  map[string][]byte
	}{
		{[]string{"calc_test.go", "helper_test.go", "tagged_test.go"}, map[string][]byte{
			"calc_test.go":        nil,
			"calc_test_todd.go":   []byte("package calc\n\nimport \"testing\"\n\nfunc covTestAdd(t *testing.T) {}\n"),
			"helper_test.go":      nil,
			"helper_test_todd.go": []byte(helper),
			"tagged_test.go":      []byte(tagged),
			"zz_todd_test.go":     []byte("package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { covTestAdd(t) }\n"),
		}},
		{[]string{"tagged_test.go"}, map[string][]byte{"tagged_test.go": []byte(tagged)}},
		{[]string{"calc_test.go", "broken_test.go"}, nil},
	} {
		if got := asCodeFiles(dir, c.tests); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q as code: %q, want %q", c.tests, got, c.want)
		}
	}
}

// tree is every file below root, by path.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		files[path] = string(b)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return files
}
