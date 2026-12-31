package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// stdin makes text the standard input of the test.
func stdin(t *testing.T, text string) {
	t.Helper()
	name := filepath.Join(t.TempDir(), "in")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stdin
	os.Stdin = file
	t.Cleanup(func() {
		os.Stdin = was
		_ = file.Close()
	})
}

// The helper takes the asked lines from stdin. Without an input that decodes
// it prints nothing on stdout, says why on stderr and fails: never an empty
// answer (Q148, #1808).
func TestMainReadsStdin(t *testing.T) {
	if os.Getenv("TODD_CONVERT_REEXEC") == "1" {
		main()
		os.Exit(0) // no PASS on stdout
	}
	dir := filepath.Join(module(t, map[string]string{"go.mod": gomod, "shapes/shapes.go": shapes, ".todd-convert/x": ""}), ".todd-convert")
	for name, c := range map[string]struct {
		in, stdout, stderr string
		exit               int
	}{
		"asked lines":    {`[{"File":"shapes/shapes.go","Line":4}]`, `[{"File":"shapes/shapes.go","Line":20}]` + "\n", "", 0},
		"empty":          {"", "", "convert: the asked lines on stdin: unexpected end of JSON input\n", 1},
		"cut short":      {`[{"File":"shapes/shapes.go",`, "", "convert: the asked lines on stdin: unexpected end of JSON input\n", 1},
		"does not parse": {"no JSON", "", "convert: the asked lines on stdin: invalid character 'o' in literal null (expecting 'u')\n", 1},
	} {
		t.Run(name, func(t *testing.T) {
			helper := exec.Command(os.Args[0], "-test.run=^TestMainReadsStdin$")
			helper.Dir = dir
			helper.Env = append(os.Environ(), "TODD_CONVERT_REEXEC=1")
			helper.Stdin = strings.NewReader(c.in)
			var stdout, stderr bytes.Buffer
			helper.Stdout, helper.Stderr = &stdout, &stderr

			_ = helper.Run()

			if exit := helper.ProcessState.ExitCode(); exit != c.exit || stdout.String() != c.stdout || stderr.String() != c.stderr {
				t.Errorf("exit code %d, stdout %q, stderr %q; want %d, %q, %q", exit, &stdout, &stderr, c.exit, c.stdout, c.stderr)
			}
		})
	}
}
