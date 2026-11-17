package runner

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"time"
)

// A command that cannot start is an error that says why: here its dir is
// gone.
func TestRunWithinCannotStart(t *testing.T) {
	_, _, _, err := Exec{}.RunWithin(filepath.Join(t.TempDir(), "gone"), time.Minute, []string{"true"})

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want the missing dir", err)
	}
}
