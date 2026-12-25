package cycle

import (
	"maps"
	"slices"
	"testing"
)

// Mutation in diff mode needs the HEAD version of each changed file (#361):
// a file HEAD has comes with that version, a file HEAD lacks is added.
func TestHeads(t *testing.T) {
	dir, git := inMemory(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"}, nil)

	heads, added := Heads(git, dir, Rev(git.HeadID), map[string]string{
		"calc/calc.go": "package calc\n\nvar x = 1\n",
		"calc/mul.go":  "package calc\n",
	})

	if want := map[string]string{"calc/calc.go": "package calc\n"}; !maps.Equal(heads, want) {
		t.Errorf("heads: got %q, want %q", heads, want)
	}
	if want := []string{"calc/mul.go"}; !slices.Equal(added, want) {
		t.Errorf("added: got %q, want %q", added, want)
	}
}
