package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// swapAnswer is the answer of the helper's log form, as pass one reads it.
type swapAnswer struct {
	Command  string
	Env      []string
	Overlay  map[string]string
	LostExit string
}

// Pass one asks the helper for the swap of log.go (#2068), so that only one
// program knows it: the go command, what its environment needs on top of the
// caller's, the overlay, and the exit code of a process that lost a line.
func TestAskedForTheLog(t *testing.T) {
	goroot, cache, dir := realGoroot(t), t.TempDir(), t.TempDir()
	goInPath(t, goroot, cache, "")
	var out bytes.Buffer

	err := asked([]string{"log", dir}, &out)

	var got swapAnswer
	if err != nil || json.Unmarshal(out.Bytes(), &got) != nil {
		t.Fatalf("asked: %v, output %q", err, out.Bytes())
	}
	links, _ := filepath.Glob(filepath.Join(cache, "todd-goroot-*"))
	if len(links) != 1 {
		t.Fatalf("links %q, want one", links)
	}
	want := swapAnswer{
		Command:  filepath.Join(links[0], "bin", "go"),
		Env:      []string{"GOROOT=" + links[0], "GOTOOLCHAIN=local"},
		Overlay:  map[string]string{filepath.Join(links[0], "src", "internal", "testlog", "log.go"): filepath.Join(dir, "log.go")},
		LostExit: "87",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "log.go")); err != nil || string(b) != swappedLog {
		t.Errorf("the overlay's file is not the swapped log (%v)", err)
	}
}

// Without the swap the answer has no overlay (#2068): the caller builds as
// before and knows that its binaries log nothing.
func TestAskedForTheLogWithoutTheSwap(t *testing.T) {
	goInPath(t, realGoroot(t), filepath.Join(t.TempDir(), "none"), "")
	var out bytes.Buffer

	err := asked([]string{"log", t.TempDir()}, &out)

	var got swapAnswer
	if err != nil || json.Unmarshal(out.Bytes(), &got) != nil {
		t.Fatalf("asked: %v, output %q", err, out.Bytes())
	}
	if want := (swapAnswer{Command: "go", LostExit: "87"}); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// Pass one asks the helper what the logs of one run say (#2068): the files
// relative to the root, by the rules of the coverage map.
func TestAskedForTheReads(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	logs := t.TempDir()
	writeFiles(t, root, map[string]string{"a/a.txt": "x\n", "b/b.txt": "x\n"})
	writeFiles(t, logs, map[string]string{"r.1": "open a.txt\nopen ../b\n", "r.2": "stat " + root + "/b/b.txt\n"})
	var out bytes.Buffer

	err = asked([]string{"reads", logs, filepath.Join(root, "a"), root}, &out)

	var got *reads
	if err != nil || json.Unmarshal(out.Bytes(), &got) != nil {
		t.Fatalf("asked: %v, output %q", err, out.Bytes())
	}
	if want := (&reads{Files: []string{"a/a.txt"}, Dirs: []string{"b"}, Stats: []string{"b/b.txt"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

// Any other argument is the test timeout of a run of the units, as before
// (#2068): the units go to the standard output.
func TestAskedForTheUnits(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":                "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go":           "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		".todd-units/only.json": `[{"Package":"example.com/m/a","Test":"TestA"}]`,
	})
	t.Chdir(dir)
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = file

	err = asked([]string{"1m"}, io.Discard)

	os.Stdout = stdout
	_ = file.Close()
	b, readErr := os.ReadFile(file.Name())
	var got struct{ Units []struct{ Test string } }
	if err != nil || readErr != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("asked: %v, %v, output %q", err, readErr, b)
	}
	if len(got.Units) != 1 || got.Units[0].Test != "TestA" {
		t.Errorf("units %+v, want TestA alone", got.Units)
	}
}
