package main

import (
	"os"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner's vet sees the source as written when the inherited GOFLAGS
// asks for coverage, as todd's units run does (#1312): the literal 1 -> 2
// mutant still gives one finding of bools.
func TestRealRunnerVetFindingsUnderCover(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Either(a int) bool { return a == 2 || a == 2 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	t.Chdir(root)
	t.Setenv("GOFLAGS", os.Getenv("GOFLAGS")+" -cover")
	rr := realRunner(root)

	rr.oneBuildOutput([]mutant{{N: 1, ID: "a"}}, "calc")

	if got, want := rr.vetFindings(), map[string]int{"bools": 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
