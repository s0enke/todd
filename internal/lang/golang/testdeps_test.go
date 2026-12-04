package golang

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.TestDepser = Go{}

// A package's tests link, before an edit, what its build links, what its
// tests and external tests import with their deps, and what the test
// binary links (#985): a new test file's import of one of those runs no
// init the old tests didn't. A package is found by its dir; another dir's
// package doesn't count, and a dir without one links nothing.
func TestTestDeps(t *testing.T) {
	stdout := []byte(`{"ImportPath": "path", "Standard": true}
{"ImportPath": "io/fs", "Standard": true, "Deps": ["path"]}
{"ImportPath": "expvar", "Standard": true}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["io/fs", "path"]}
{"ImportPath": "example.com/calc/toy", "Dir": "/m/toy", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["expvar"]}
{"ImportPath": "example.com/calc/check", "Dir": "/m/check", "Module": {"Dir": "/m"}, "Match": ["./..."], "Deps": ["example.com/calc", "io/fs", "path"], "XTestImports": ["example.com/calc/toy"]}
{"ImportPath": "example.com/calc/check.test", "Name": "main", "Deps": ["example.com/calc/toy", "expvar"]}
`)
	set := func(paths ...string) map[string]bool {
		s := map[string]bool{}
		for _, p := range paths {
			s[p] = true
		}
		return s
	}
	for dir, want := range map[string]map[string]bool{
		".":     set("example.com/calc", "io/fs", "path"),
		"check": set("example.com/calc/check", "example.com/calc", "io/fs", "path", "example.com/calc/toy", "expvar"),
		"toy":   set("example.com/calc/toy", "expvar"),
		"none":  set(),
	} {
		if got, err := (Go{}).TestDeps(stdout, dir); err != nil || !maps.Equal(got, want) {
			t.Errorf("TestDeps(%s) = %v, %v; want %v", dir, got, err, want)
		}
	}
	if _, err := (Go{}).TestDeps([]byte(`{"ImportPath": "example.com/calc"`), "."); err == nil {
		t.Error("a cut stream: no error")
	}
}
