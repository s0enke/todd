package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A program that a test starts leaves an open line, as os.StartProcess writes
// it (#2068). One outside the module is in the record by its path: what it
// reads is in no log. A file that is no program, a folder and a name that is
// gone after the run do not count, and a program in the module is one of its
// files.
func TestReadsOfPrograms(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	writeFiles(t, root, map[string]string{"tool": "x\n"})
	writeFiles(t, outside, map[string]string{"b": "x\n", "a": "x\n", "data": "x\n", "stat": "x\n"})
	if err := errors.Join(os.Chmod(filepath.Join(root, "tool"), 0o755), os.Chmod(filepath.Join(outside, "a"), 0o100),
		os.Chmod(filepath.Join(outside, "b"), 0o755), os.Chmod(filepath.Join(outside, "data"), 0o644), os.Chmod(filepath.Join(outside, "stat"), 0o755)); err != nil {
		t.Fatal(err)
	}
	log := "# test log\nopen tool\n"
	for _, name := range []string{"b", "a", "b", "data", "gone", ""} {
		log += "open " + outside + "/" + name + "\n"
	}
	log += "stat " + outside + "/stat\n"

	got := readsOf([]byte(log), root, root)

	want := reads{Files: []string{"tool"}, Programs: []string{outside + "/a", outside + "/b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}
