package golang

import (
	"bytes"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// MutationFiles ships the helper's vet source (#1272) beside the others:
// it maps a failed one build's vet findings to the mutants whose arms hold
// them.
func TestPassOneFilesVetArm(t *testing.T) {
	fm := Go{}.PassOneFor(lang.PassOneRun{}).(passOne).MutationFiles("calc", nil)

	if len(passOneVetArm) == 0 || !bytes.Equal(fm[".todd-passone/vetarm.go"], passOneVetArm) {
		t.Error("vetarm.go is not the embedded helper source")
	}
}
