package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Without an answer the helper prints nothing on stdout, and on stderr only
// the error of the load: todd shows the last lines of stderr in its
// todd-error, and a trace would push the reason out of them (#2231).
func TestMainSaysWhyThereIsNoAnswer(t *testing.T) {
	if os.Getenv("TODD_BINDINGS_REEXEC") == "1" {
		main()
		return
	}
	root := module(t, map[string]string{"go.mod": "module\n", "a.go": "package m\n", ".todd-bindings/x": ""})
	_, problem := bindings(root)
	if problem == nil {
		t.Fatal("the module has bindings; want an error")
	}
	helper := exec.Command(os.Args[0], "-test.run=^TestMainSaysWhyThereIsNoAnswer$")
	helper.Dir = filepath.Join(root, ".todd-bindings")
	helper.Env = append(os.Environ(), "TODD_BINDINGS_REEXEC=1")
	var stdout, stderr bytes.Buffer
	helper.Stdout, helper.Stderr = &stdout, &stderr

	_ = helper.Run()

	if code := helper.ProcessState.ExitCode(); code != 1 || stdout.Len() != 0 || stderr.String() != problem.Error()+"\n" {
		t.Errorf("exit code %d, stdout %q, stderr %q; want 1, no stdout and %q", code, &stdout, &stderr, problem)
	}
}
