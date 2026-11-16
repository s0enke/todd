package main

import (
	"strings"
	"testing"
)

// todd result in a dir in no project root prints todd's error and exits 1
// (#278): the problems are check.TestResultProblems'.
func TestMainResultFails(t *testing.T) {
	dir := t.TempDir()

	out, errOut, code := mainRun(t, t.TempDir(), tempFile(t, ""), nil, "result", dir)

	if code != 1 || out != "" || !strings.HasPrefix(errOut, "todd-error: todd found no project root at or above "+dir) {
		t.Errorf("exit %d, stdout %q, stderr %q; want todd's error, exit 1", code, out, errOut)
	}
}
