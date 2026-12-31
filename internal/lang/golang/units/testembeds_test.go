package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// With no package whose tests embed, testEmbeds asks no go list: there is
// none on this PATH.
func TestTestEmbedsAsksNothingForNoPackage(t *testing.T) {
	t.Setenv("PATH", "")

	if got, err := testEmbeds(nil, nil); err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want none", got, err)
	}
}

// A list that is no JSON is an error. The go command here is a script.
func TestTestEmbedsOfABrokenList(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\necho '{]'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	if got, err := testEmbeds([]string{"example.com/m/a"}, nil); err == nil {
		t.Errorf("got %v and no error", got)
	}
}

// Embedded files go list can't tell are the run's error: without them a
// changed one would not rerun its tests.
func TestRunFailsWithoutTestEmbeds(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed none.txt\nvar in string\n\nfunc TestIn(t *testing.T) { _ = in }\n",
	})
	t.Chdir(dir)
	stdin(t, "null")

	if err := run("1m"); err == nil || !strings.HasPrefix(err.Error(), "go list -test: ") {
		t.Errorf("run: %v, want the error of go list -test", err)
	}
}
