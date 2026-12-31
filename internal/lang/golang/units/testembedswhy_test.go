package main

import (
	"strings"
	"testing"
)

// The error of a test embed that matches no file says which one (#1528): it
// has what go list printed.
func TestRunSaysWhichTestEmbedIsMissing(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed none.txt\nvar in string\n\nfunc TestIn(t *testing.T) { _ = in }\n",
	})
	t.Chdir(dir)
	stdin(t, "null")

	if err := run("1m"); err == nil || !strings.Contains(err.Error(), "none.txt") {
		t.Errorf("run: %v, want an error that names none.txt", err)
	}
}
