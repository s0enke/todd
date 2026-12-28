package golang

import (
	"maps"
	"testing"
)

// The mutation wrapper builds with cgo off and the listing may be made with
// it on, so a file a build condition leaves out of the listing may be in the
// mutants' build: what it links is unknown, and so is the reach (#1391). A
// linked package's own test files are in no other package's build.
func TestTestDepDirsOfAPackageWithFilesABuildConditionLeavesOut(t *testing.T) {
	stdout := []byte(`{"ImportPath": "x/out", "Dir": "/cache/x/out", "GoFiles": ["x.go"], "IgnoredGoFiles": ["x_windows.go"]}
{"ImportPath": "m/code", "Dir": "/m/code", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["code.go"], "IgnoredGoFiles": ["code_test.go", "nocgo.go"]}
{"ImportPath": "m/asm", "Dir": "/m/asm", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["asm.go"], "IgnoredOtherFiles": ["nocgo.s"]}
{"ImportPath": "m/test", "Dir": "/m/test", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["test.go"], "IgnoredGoFiles": ["nocgo_test.go"]}
{"ImportPath": "m/linkscode", "Dir": "/m/linkscode", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["a.go"], "Deps": ["m/code"]}
{"ImportPath": "m/linkstest", "Dir": "/m/linkstest", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["a.go"], "Deps": ["m/test"]}
{"ImportPath": "m/outside", "Dir": "/m/outside", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["a.go"], "Deps": ["x/out"]}
`)
	for _, tc := range []struct {
		name, dir string
		want      map[string]bool // nil: unknown
	}{
		{"production code", "code", nil},
		{"assembly", "asm", nil},
		{"a test file of its own", "test", nil},
		{"production code of a linked package", "linkscode", nil},
		{"a test file of a linked package", "linkstest", map[string]bool{"linkstest": true, "test": true}},
		{"code outside the tree", "outside", map[string]bool{"outside": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Go{}.TestDepDirs(stdout, tc.dir)

			if err != nil || !maps.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Errorf("TestDepDirs(%s) = %#v, %v; want %#v", tc.dir, got, err, tc.want)
			}
		})
	}
}

// A C, assembly or SWIG file can include any file of the tree, and go list
// does not say which: the reach of a package that links one from the tree
// is nil, unknown (#1391). One outside the tree includes nothing of it.
func TestTestDepDirsOfAPackageThatCompilesOtherLanguages(t *testing.T) {
	stdout := []byte(`{"ImportPath": "x/cgo", "Dir": "/cache/x/cgo", "CgoFiles": ["x.go"], "SFiles": ["x.s"]}
{"ImportPath": "m/cgo", "Dir": "/m/cgo", "Module": {"Dir": "/m"}, "Match": ["./..."], "CgoFiles": ["cgo.go"]}
{"ImportPath": "m/asm", "Dir": "/m/asm", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["asm.go"], "SFiles": ["asm.s"]}
{"ImportPath": "m/swig", "Dir": "/m/swig", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["swig.go"], "SwigFiles": ["swig.swig"]}
{"ImportPath": "m/swigcxx", "Dir": "/m/swigcxx", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["swigcxx.go"], "SwigCXXFiles": ["swigcxx.swigcxx"]}
{"ImportPath": "m/linker", "Dir": "/m/linker", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["linker.go"], "Deps": ["m/cgo"]}
{"ImportPath": "m/outside", "Dir": "/m/outside", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["outside.go"], "Deps": ["x/cgo"]}
`)
	for _, tc := range []struct {
		name, dir string
		want      map[string]bool // nil: unknown
	}{
		{"cgo", "cgo", nil},
		{"assembly", "asm", nil},
		{"SWIG for C", "swig", nil},
		{"SWIG for C++", "swigcxx", nil},
		{"cgo of a linked package", "linker", nil},
		{"cgo and assembly outside the tree", "outside", map[string]bool{"outside": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Go{}.TestDepDirs(stdout, tc.dir)

			if err != nil || !maps.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Errorf("TestDepDirs(%s) = %#v, %v; want %#v", tc.dir, got, err, tc.want)
			}
		})
	}
}
