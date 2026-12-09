package cycle

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// A file to diff for the kept lines that does not write is a problem that
// says so (#1194). It swaps writeFile: not parallel.
func TestKeptLinesWriteFails(t *testing.T) {
	writeFile = func(string, []byte, os.FileMode) error { return errors.New("no space left on device") }
	t.Cleanup(func() { writeFile = os.WriteFile })

	kept, problem := KeptLines("calc/calc.go", []byte("a\n"), []byte("b\n"))

	if kept != nil || !strings.HasPrefix(problem, "todd could not compare calc/calc.go with HEAD (no space left on device") {
		t.Errorf("got %v, %q; want the write's problem", kept, problem)
	}
}
