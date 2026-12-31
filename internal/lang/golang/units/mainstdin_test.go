package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The helper takes the tests to run from stdin: null is every test, an empty
// list none. Without an input that decodes it prints nothing on stdout, says
// why on stderr and fails: never an empty answer (Q148, #1808).
func TestMainReadsStdin(t *testing.T) {
	if os.Getenv("TODD_UNITS_REEXEC") == "1" {
		os.Args = []string{"units", "1m"}
		main()
		os.Exit(0) // no PASS on stdout
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n\nfunc TestB(t *testing.T) {}\n",
	})
	for name, c := range map[string]struct {
		in     string
		tests  []string
		stderr string
	}{
		"listed tests":   {`[{"Package":"example.com/m/a","Test":"TestB"}]`, []string{"TestB"}, ""},
		"every test":     {"null", []string{"TestA", "TestB"}, ""},
		"no test":        {"[]", nil, ""},
		"empty":          {"", nil, "units: the tests to run on stdin: unexpected end of JSON input\n"},
		"cut short":      {`[{"Package":"example.com/m/a",`, nil, "units: the tests to run on stdin: unexpected end of JSON input\n"},
		"does not parse": {"no JSON", nil, "units: the tests to run on stdin: invalid character 'o' in literal null (expecting 'u')\n"},
	} {
		t.Run(name, func(t *testing.T) {
			helper := exec.Command(os.Args[0], "-test.run=^TestMainReadsStdin$")
			helper.Dir = dir
			helper.Env = append(os.Environ(), "TODD_UNITS_REEXEC=1")
			helper.Stdin = strings.NewReader(c.in)
			var stdout, stderr bytes.Buffer
			helper.Stdout, helper.Stderr = &stdout, &stderr

			_ = helper.Run()

			exit := helper.ProcessState.ExitCode()
			if c.stderr != "" {
				if exit != 1 || stdout.Len() > 0 || stderr.String() != c.stderr {
					t.Errorf("exit code %d, stdout %q, stderr %q; want 1, none, %q", exit, &stdout, &stderr, c.stderr)
				}
				return
			}
			var got struct{ Units []struct{ Test string } }
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || exit != 0 {
				t.Fatalf("exit code %d (%v), stdout %q, stderr %q", exit, err, &stdout, &stderr)
			}
			var tests []string
			for _, u := range got.Units {
				tests = append(tests, u.Test)
			}
			if !slices.Equal(tests, c.tests) {
				t.Errorf("units %q, want %q", tests, c.tests)
			}
		})
	}
}
