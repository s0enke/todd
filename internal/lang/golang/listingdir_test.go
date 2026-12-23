package golang

import (
	"reflect"
	"strings"
	"testing"
)

// A check keeps a listing for each tree of the same content, wherever it is
// (#1834): what is read from a listing does not depend on the dir the
// module was listed in.
func TestListingReadsTheSameInAnotherDir(t *testing.T) {
	const listing = `{"ImportPath": "testing", "Dir": "/usr/local/go/src/testing", "Standard": true}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "TestGoFiles": ["calc_test.go"], "TestImports": ["example.com/calc/fixture", "testing"]}
{"ImportPath": "example.com/calc/fixture", "Dir": "/m/fixture", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["fixture.go"], "Imports": ["testing"], "Deps": ["testing"]}
`
	g := Go{}
	for name, read := range map[string]func(stdout []byte) (any, error){
		"ParseDeps":         func(b []byte) (any, error) { return g.ParseDeps(b) },
		"ParseBuildDeps":    func(b []byte) (any, error) { return g.ParseBuildDeps(b) },
		"ParseTestPackages": func(b []byte) (any, error) { return g.ParseTestPackages(b) },
		"BuiltFiles":        func(b []byte) (any, error) { return g.BuiltFiles(b) },
		"BuiltTestFiles":    func(b []byte) (any, error) { return g.BuiltTestFiles(b) },
		"TestDeps":          func(b []byte) (any, error) { return g.TestDeps(b, ".") },
		"TestDepDirs":       func(b []byte) (any, error) { return g.TestDepDirs(b, ".") },
	} {
		t.Run(name, func(t *testing.T) {
			here, err := read([]byte(listing))
			if err != nil || reflect.ValueOf(here).Len() == 0 {
				t.Fatalf("got %v, %v; want something read", here, err)
			}

			there, err := read([]byte(strings.ReplaceAll(listing, `"/m`, `"/tmp/todd-shadow-2/m`)))

			if err != nil || !reflect.DeepEqual(there, here) {
				t.Errorf("in another dir %v, %v; want %v", there, err, here)
			}
		})
	}
}
