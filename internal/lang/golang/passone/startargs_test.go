package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Each start of a test binary has the exit rule of `go test` (#1895): the
// copy of the tree's run with no mutant, and a mutant's run in the copy, on
// its own build and in the one build. The fake go command builds a binary
// that logs its arguments and passes; it builds no units helper (#2068), whose
// start is not one of a test binary.
func TestRealRunnerStartArgs(t *testing.T) {
	bin := t.TempDir()
	log, binary := filepath.Join(bin, "log"), filepath.Join(bin, "binary")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n"
	root := fixture.Committed(t, map[string]string{
		"calc/calc.go":                  "package calc\n",
		".todd-passone/bin/onebuild":    script,
		".todd-passone/overlays/1.json": `{}`,
	})
	if err := os.Chmod(filepath.Join(root, ".todd-passone", "bin", "onebuild"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		binary:                   script,
		filepath.Join(bin, "go"): "#!/bin/sh\n[ \"$1\" = test ] || exit 1\nfor a; do [ \"$prev\" = -o ] && cp '" + binary + "' \"$a\"; prev=$a; done\nexit 0\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Chdir(root)
	rr := realRunner(root)
	m := mutant{N: 1, LimitMs: 60000, Runs: []string{"^(TestIn)$"}, ChildRuns: []string{"^(TestChild)$"}}

	if problem := rr.tree([]mutant{m}, "calc"); problem != "" {
		t.Fatal(problem)
	}
	for name, v := range map[string]string{"child": rr.child(m, "calc"), "own build": rr.mutant(m, nil, "calc"), "one build": rr.switched(m, "calc")} {
		if v != "escaped" {
			t.Errorf("%s: %s, want escaped", name, v)
		}
	}

	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(string(b)), "\n")
	// The run with no mutant and a mutant's run have the same flags (#2134): a
	// test that fails only under testing.Verbose() must not look like a detection.
	child := "-test.run=^(TestChild)$ -test.v=test2json -test.failfast -test.paniconexit0"
	in := "-test.run=^(TestIn)$ -test.v=test2json -test.failfast -test.paniconexit0"
	if want := []string{child, child, in, in}; !slices.Equal(got, want) {
		t.Errorf("starts with %q, want %q", got, want)
	}
}
