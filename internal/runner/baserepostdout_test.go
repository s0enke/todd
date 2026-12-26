package runner

import (
	"os/exec"
	"testing"
)

// BaseRepo prints nothing of its own on stdout: a run in it that answers
// there (#1809, a mutation run's preamble) is read strictly.
func TestBaseRepoStdoutIsTheRunsOwn(t *testing.T) {
	dir := t.TempDir()
	if err := WriteFiles(dir, map[string][]byte{
		"calc/calc.go":            []byte("package calc\n\nvar x = 1\n"),
		"calc/mul.go":             []byte("package calc\n"),
		".todd-base/calc/calc.go": []byte("package calc\n"),
		".todd-new":               []byte("calc/mul.go\x00"),
	}); err != nil {
		t.Fatal(err)
	}
	argv := BaseRepo([]string{"echo", "answer"})
	run := exec.Command(argv[0], argv[1:]...)
	run.Dir = dir

	out, err := run.Output()

	if err != nil || string(out) != "answer\n" {
		t.Errorf("stdout %q, %v; want only the run's own", out, err)
	}
}
