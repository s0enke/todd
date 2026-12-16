package golang

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.TestDepDirser = Go{}

// A package's tests reach the module's packages they link, by dir relative
// to the module root (#1389): go list knows each one's Dir, and the
// standard library is no dir of the project.
func TestTestDepDirs(t *testing.T) {
	stdout := []byte(`{"ImportPath": "path", "Standard": true}
{"ImportPath": "io/fs", "Standard": true, "Deps": ["path"]}
{"ImportPath": "expvar", "Standard": true}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["io/fs", "path"]}
{"ImportPath": "example.com/calc/toy", "Dir": "/m/lib/toy", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["expvar"]}
{"ImportPath": "example.com/calc/check", "Dir": "/m/check", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["example.com/calc", "io/fs", "path"], "XTestImports": ["example.com/calc/toy"]}
{"ImportPath": "example.com/calc/check.test", "Name": "main", "Deps": ["example.com/calc/toy", "expvar"]}
`)
	set := func(dirs ...string) map[string]bool {
		s := map[string]bool{}
		for _, d := range dirs {
			s[d] = true
		}
		return s
	}
	for dir, want := range map[string]map[string]bool{
		".":       set("."),
		"check":   set("check", ".", "lib/toy"),
		"lib/toy": set("lib/toy"),
		"none":    set(),
	} {
		if got, err := (Go{}).TestDepDirs(stdout, dir); err != nil || !maps.Equal(got, want) {
			t.Errorf("TestDepDirs(%s) = %v, %v; want %v", dir, got, err, want)
		}
	}
	if _, err := (Go{}).TestDepDirs([]byte(`{"ImportPath": "example.com/calc"`), "."); err == nil {
		t.Error("a cut stream: no error")
	}
}
