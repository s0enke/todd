package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// MutationFiles writes each mutant's overlay from the mutated file core sends
// by mutant ID (#1137): the adapter applies no diff, and a mutant core sends
// none for gets no overlay, so the helper errors it and todd reruns it.
func TestPassOneOverlaysFromMutated(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"d1","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":1,"MutatorName":"x"}},` +
		`{"ID":"m2","Diff":"d2","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":2,"MutatorName":"y"}}` +
		`]}`)

	fm := Go{}.PassOneFor(lang.PassOneRun{Listing: listing, Checked: true, Mutated: map[string]string{"m2": "core's\n"}}).(filesMutator).MutationFiles("calc", nil)

	if _, ok := fm[".todd-passone/overlays/1.go"]; ok {
		t.Error("overlays/1.go written for a mutant core sent no file for")
	}
	if got := string(fm[".todd-passone/overlays/2.go"]); got != "core's\n" {
		t.Errorf("overlays/2.go = %q; want the file core sent", got)
	}
}
