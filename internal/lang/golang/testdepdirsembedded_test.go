package golang

import (
	"maps"
	"testing"
)

// A test may run a copy of an embedded .go file (#1913): the reach holds the
// dir of the package that compiles the file, and of all it links, for each
// one a linked package or the package's own tests embed. The reach is nil,
// unknown, if no listed package compiles the file; one only a test build
// compiles counts so. The standard library's embeds are no files of the
// project.
func TestTestDepDirsOfEmbeddedGoFiles(t *testing.T) {
	stdout := []byte(`{"ImportPath": "std", "Dir": "/go/src/std", "Standard": true, "EmbedFiles": ["testdata/x.go"]}
{"ImportPath": "m/util", "Dir": "/m/util", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["util.go"], "Deps": ["std"]}
{"ImportPath": "m/calc", "Dir": "/m/calc", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "EmbedFiles": ["neg/main.go", "page/page.html"]}
{"ImportPath": "m/calc/neg", "Dir": "/m/calc/neg", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"], "Deps": ["m/util", "std"]}
{"ImportPath": "m/calc/page", "Dir": "/m/calc/page", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["page.go"]}
{"ImportPath": "m/shop", "Dir": "/m/shop", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["shop.go"], "Deps": ["m/calc"]}
{"ImportPath": "m/in", "Dir": "/m/in", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["in.go"], "TestEmbedFiles": ["prog/main.go"]}
{"ImportPath": "m/in/prog", "Dir": "/m/in/prog", "Module": {"Dir": "/m"}, "Match": ["./..."], "CgoFiles": ["main.go"]}
{"ImportPath": "m/ex", "Dir": "/m/ex", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["ex.go"], "XTestEmbedFiles": ["prog/main.go"]}
{"ImportPath": "m/ex/prog", "Dir": "/m/ex/prog", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"]}
{"ImportPath": "m/user", "Dir": "/m/user", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["user.go"], "Deps": ["m/ex", "m/in"]}
{"ImportPath": "m/chain", "Dir": "/m/chain", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["chain.go"], "EmbedFiles": ["a/main.go"]}
{"ImportPath": "m/chain/a", "Dir": "/m/chain/a", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"], "EmbedFiles": ["b/main.go"]}
{"ImportPath": "m/chain/a/b", "Dir": "/m/chain/a/b", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"], "Deps": ["m/util", "std"]}
{"ImportPath": "m/lost", "Dir": "/m/lost", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["lost.go"], "EmbedFiles": ["testdata/main.go"]}
{"ImportPath": "m/tested", "Dir": "/m/tested", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["tested.go"], "EmbedFiles": ["t/t_test.go"]}
{"ImportPath": "m/tested/t", "Dir": "/m/tested/t", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["t.go"], "TestGoFiles": ["t_test.go"]}
{"ImportPath": "m/tested/t [m/tested/t.test]", "ForTest": "m/tested/t", "Dir": "/m/tested/t", "Module": {"Dir": "/m"}, "GoFiles": ["t.go", "t_test.go"]}
`)
	for _, tc := range []struct {
		name, dir string
		want      []string // nil: unknown
	}{
		{"it embeds a program's file, and a data file beside another package", "calc", []string{"calc", "calc/neg", "util"}},
		{"a linked package embeds it", "shop", []string{"shop", "calc", "calc/neg", "util"}},
		{"its own tests embed it", "in", []string{"in", "in/prog"}},
		{"its external tests embed it", "ex", []string{"ex", "ex/prog"}},
		{"a linked package's tests embed it", "user", []string{"user", "in", "ex"}},
		{"the embedded program embeds a further one", "chain", []string{"chain", "chain/a", "chain/a/b", "util"}},
		{"only the standard library embeds", "util", []string{"util"}},
		{"no listed package compiles it", "lost", nil},
		{"only a test build compiles it", "tested", nil},
		{"no package in the dir", "none", []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := map[string]bool{}
			for _, d := range tc.want {
				want[d] = true
			}

			got, err := Go{}.TestDepDirs(stdout, tc.dir)

			if err != nil || !maps.Equal(got, want) || (got == nil) != (tc.want == nil) {
				t.Errorf("TestDepDirs(%s) = %#v, %v; want %#v", tc.dir, got, err, tc.want)
			}
		})
	}
}
