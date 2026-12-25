package base

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// FileBy is File, whatever the port: a record holds its contents itself
// (#1669).
func TestRecordFileBy(t *testing.T) {
	r := Record{Files: map[string]string{"calc.toy": "hash"}, Contents: map[string]string{"hash": add}}

	got, err := r.FileBy(vcstest.Memory{}, "", "calc.toy")
	_, newErr := r.FileBy(vcstest.Memory{}, "", "new.toy")

	if string(got) != add || err != nil || newErr == nil {
		t.Errorf("got %q, %v; new file %v; want calc.toy's content, and an error for the new file", got, err, newErr)
	}
}
