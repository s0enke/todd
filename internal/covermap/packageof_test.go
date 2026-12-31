package covermap

import "testing"

// The package of a file is the one that is the file, else the one of the
// nearest dir at or above it, the root's included.
func TestPackageOf(t *testing.T) {
	pkgs := map[string]string{"calc": "calc", "deep": "calc/deep", "CaseTest": "tests/CaseTest.toy"}
	withRoot := map[string]string{"root": ".", "calc": "calc"}
	for _, tc := range []struct {
		name string
		pkgs map[string]string
		file string
		want string
		ok   bool
	}{
		{"the dir of a package", pkgs, "calc/calc.toy", "calc", true},
		{"the nearest dir above", pkgs, "calc/testdata/in/a.txt", "calc", true},
		{"the nearer of two packages", pkgs, "calc/deep/d.toy", "deep", true},
		{"a package that is a file", pkgs, "tests/CaseTest.toy", "CaseTest", true},
		{"no package at or above it", pkgs, "tests/other.toy", "", false},
		{"no package at the root", pkgs, "main.toy", "", false},
		{"the package at the root", withRoot, "docs/a.md", "root", true},
	} {
		if got, ok := PackageOf(tc.pkgs, tc.file); got != tc.want || ok != tc.ok {
			t.Errorf("%s: PackageOf(%q) = %q, %v, want %q, %v", tc.name, tc.file, got, ok, tc.want, tc.ok)
		}
	}
}
