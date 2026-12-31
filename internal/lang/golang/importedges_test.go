package golang

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.ImportEdger = Go{}

// edgeStream is a listing of m/p, whose test binary links m/a and m/b, and of
// m/none, which has no test binary.
const edgeStream = `{"ImportPath": "m/a", "Match": ["./..."]}
{"ImportPath": "m/b", "Match": ["./..."]}
{"ImportPath": "m/none", "Match": ["./..."], "Imports": ["m/b"]}
{"ImportPath": "m/p", "Match": ["./..."], "Imports": ["m/a", "m/b"]}
{"ImportPath": "m/p [m/p.test]", "Match": ["./..."], "ForTest": "m/p", "Imports": ["m/a", "m/b"]}
{"ImportPath": "m/p.test", "Name": "main", "Deps": ["m/a", "m/b", "m/p [m/p.test]"], "Imports": ["m/p [m/p.test]"]}
`

// The hash of a test package changes with an import between two packages that
// its test binary links, and with nothing else (#2233).
func TestParseImportEdges(t *testing.T) {
	was, err := Go{}.ParseImportEdges([]byte(edgeStream))
	if err != nil || len(was) != 1 || was["m/p"] == "" {
		t.Fatalf("got %v (%v), want a hash for m/p alone", was, err)
	}
	for _, c := range []struct {
		name, old, new string
		same           bool
	}{
		{"a new import between linked packages", `"m/a", "Match": ["./..."]`, `"m/a", "Match": ["./..."], "Imports": ["m/b"]`, false},
		{"an import less of a package that keeps another one", `"ForTest": "m/p", "Imports": ["m/a", "m/b"]`, `"ForTest": "m/p", "Imports": ["m/a"]`, false},
		{"the imports in another order", `"ForTest": "m/p", "Imports": ["m/a", "m/b"]`, `"ForTest": "m/p", "Imports": ["m/b", "m/a"]`, true},
		{"an import of a package that is not linked", `"m/none", "Match": ["./..."], "Imports": ["m/b"]`, `"m/none", "Match": ["./..."], "Imports": ["m/a"]`, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			stream := strings.Replace(edgeStream, c.old, c.new, 1)
			if stream == edgeStream {
				t.Fatal("the change is not in the stream")
			}

			is, err := Go{}.ParseImportEdges([]byte(stream))

			if err != nil || (is["m/p"] == was["m/p"]) != c.same {
				t.Errorf("got %v (%v), was %v; want the same: %v", is, err, was, c.same)
			}
		})
	}
}

// A stream that is no JSON is an error, as for ParseDeps.
func TestParseImportEdgesBrokenOutput(t *testing.T) {
	if got, err := (Go{}).ParseImportEdges([]byte(`{"ImportPath": "m/p"`)); err == nil {
		t.Errorf("got %v and no error, want an error", got)
	}
}
