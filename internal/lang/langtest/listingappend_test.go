package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The listing's tree applies each change once (#1409): an earlier step's
// append to a new file, then a denied step's edit of it, holds as in the
// catalogue.
func TestCheckListingAfterAnAppend(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	notes := corpus.Change{File: "notes.toy", Append: "notes() {\n\t:\n}\n"}
	r := Row{
		Name: "s/step2", Want: "green",
		Files:   map[string]string{"calc.toy": calc, "calc_test.toy": calcTest},
		Changes: []corpus.Change{notes},
		Before:  []corpus.Change{notes},
		Step:    corpus.Change{File: "notes.toy", Old: "\t:\n", New: "\ttrue\n"},
		Reach:   map[string][]string{".": {"."}},
	}

	if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
