package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The tree of the calls check applies each change once (#2069): an append of
// an earlier step to a new file, then an edit of it by a denied step.
func TestCheckCallsAfterAnAppend(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	notes := corpus.Change{File: "notes.toy", Append: "notes() {\n\t:\n}\n"}
	r := Row{
		Name: "s/step2", Want: "green",
		Files:   map[string]string{"calc.toy": calc, "calc_test.toy": calcTest},
		Changes: []corpus.Change{notes},
		Before:  []corpus.Change{notes},
		Step:    corpus.Change{File: "notes.toy", Old: "\t:\n", New: "\ttrue\n"},
		Calls:   corpus.Calls{".": {"test_add": {"calc.toy add"}}},
	}

	if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
