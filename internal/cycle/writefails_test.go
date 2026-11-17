package cycle

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// A file to diff that does not write, here on a full disk, is a problem
// that says so (#641). It swaps writeFile: not parallel.
func TestChangedLinesWriteFails(t *testing.T) {
	dir := committed(t, map[string]string{"calc/calc.go": "package calc\n"})
	writeFile = func(string, []byte, os.FileMode) error { return errors.New("no space left on device") }
	t.Cleanup(func() { writeFile = os.WriteFile })

	changed, problem := ChangedLines(dir, Rev("HEAD"), "calc/calc.go", "package calc\n\nvar x = 1\n")

	if changed != nil || !strings.HasPrefix(problem, "todd could not compare calc/calc.go with HEAD (no space left on device") {
		t.Errorf("got %v, %q; want the write's problem", changed, problem)
	}
}
