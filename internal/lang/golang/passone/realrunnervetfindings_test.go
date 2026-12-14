package main

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner counts its vet findings by analyzer (#1276): the view of the
// literal 1 -> 2 mutant gives a == 2 || a == 2, one finding of bools.
func TestRealRunnerVetFindings(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Either(a int) bool { return a == 2 || a == 2 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	t.Chdir(root)
	rr := realRunner(root)

	rr.oneBuildOutput([]mutant{{N: 1, ID: "a"}}, "calc")

	if got, want := rr.vetFindings(), map[string]int{"bools": 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
