package golang

import (
	"slices"
	"testing"
)

// ParseBuildDeps reads the same go list stream as ParseDeps, but each
// package lists only what its own build links, not what its tests import
// (#716): check's test imports toy, its build does not.
func TestParseBuildDeps(t *testing.T) {
	stdout := `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "example.com/calc", "Match": ["./..."], "Deps": ["strings"]}
{"ImportPath": "example.com/calc/toy", "Match": ["./..."]}
{"ImportPath": "example.com/calc/check", "Match": ["./..."], "Deps": ["example.com/calc", "strings"], "XTestImports": ["example.com/calc/toy"]}
{"ImportPath": "example.com/calc/check [example.com/calc/check.test]", "Match": ["./..."], "ForTest": "example.com/calc/check", "Deps": ["example.com/calc/toy"]}
{"ImportPath": "example.com/calc/check.test", "Name": "main", "Deps": ["example.com/calc/toy"]}
`
	got, err := Go{}.ParseBuildDeps([]byte(stdout))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"example.com/calc":       {"example.com/calc", "strings"},
		"example.com/calc/toy":   {"example.com/calc/toy"},
		"example.com/calc/check": {"example.com/calc", "example.com/calc/check", "strings"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for p, deps := range want {
		if g := slices.Sorted(slices.Values(got[p])); !slices.Equal(g, deps) {
			t.Errorf("%s: got %v, want %v", p, g, deps)
		}
	}
}

// A stream that is no JSON is an error, as for ParseDeps.
func TestParseBuildDepsBadStream(t *testing.T) {
	if _, err := (Go{}).ParseBuildDeps([]byte(`{"ImportPath": "example.com/calc"`)); err == nil {
		t.Error("no error for a cut stream")
	}
}
