package golang

import (
	"maps"
	"testing"
)

// go list reports an error of a package, as an embed pattern without a file,
// on the package's entry and lists less of it (#1913): the reach of a package
// that links one, in the tree or not, is nil, unknown. An error of the package's own
// tests is on an entry of their build; no other package links those.
func TestTestDepDirsOfAPackageWithAnError(t *testing.T) {
	stdout := []byte(`{"ImportPath": "x/gone", "Error": {"Err": "no required module provides package x/gone"}}
{"ImportPath": "m/bad", "Dir": "/m/bad", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"], "Error": {"Err": "pattern gen.txt: no matching files found"}}
{"ImportPath": "m/linker", "Dir": "/m/linker", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["linker.go"], "Deps": ["m/bad"]}
{"ImportPath": "m/embedder", "Dir": "/m/embedder", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["embedder.go"], "EmbedFiles": ["../bad/main.go"]}
{"ImportPath": "m/in", "Dir": "/m/in", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["in.go"]}
{"ImportPath": "m/in [m/in.test]", "ForTest": "m/in", "Dir": "/m/in", "Module": {"Dir": "/m"}, "GoFiles": ["in.go", "in_test.go"], "Error": {"Err": "pattern gen.txt: no matching files found"}}
{"ImportPath": "m/ex", "Dir": "/m/ex", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["ex.go"]}
{"ImportPath": "m/ex_test [m/ex.test]", "ForTest": "m/ex", "Dir": "/m/ex", "Module": {"Dir": "/m"}, "GoFiles": ["ex_test.go"], "Error": {"Err": "pattern gen.txt: no matching files found"}}
{"ImportPath": "m/main", "Dir": "/m/main", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"]}
{"ImportPath": "m/main.test", "Dir": "/m/main", "Module": {"Dir": "/m"}, "GoFiles": ["_testmain.go"], "Error": {"Err": "expected declaration"}}
{"ImportPath": "m/tester", "Dir": "/m/tester", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["tester.go"], "Deps": ["m/in", "m/ex"]}
{"ImportPath": "m/misser", "Dir": "/m/misser", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["misser.go"], "Deps": ["x/gone"]}
`)
	for _, tc := range []struct {
		name, dir string
		want      map[string]bool // nil: unknown
	}{
		{"its own build has it", "bad", nil},
		{"a linked package has it", "linker", nil},
		{"the program it embeds has it", "embedder", nil},
		{"its tests have it", "in", nil},
		{"its external tests have it", "ex", nil},
		{"its test binary has it", "main", nil},
		{"tests of linked packages have it", "tester", map[string]bool{"tester": true, "in": true, "ex": true}},
		{"a linked package outside the tree has it", "misser", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Go{}.TestDepDirs(stdout, tc.dir)

			if err != nil || !maps.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Errorf("TestDepDirs(%s) = %#v, %v; want %#v", tc.dir, got, err, tc.want)
			}
		})
	}
}
