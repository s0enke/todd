package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// A list names what runs (#145): of a package only the tests it names, or
// the whole package if it names test "".
func TestRunRunsTheListedTestsOnly(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":                "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go":           "package a\n\nimport \"testing\"\n\nfunc TestListed(t *testing.T) {}\n\nfunc TestOther(t *testing.T) {}\n",
		"b/b_test.go":           "package b\n\nimport \"testing\"\n\nfunc TestWhole(t *testing.T) {}\n",
		".todd-units/only.json": `[{"Package":"example.com/m/a","Test":"TestListed"},{"Package":"example.com/m/b","Test":""}]`,
	})
	t.Chdir(dir)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	out := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); out <- b }()

	err = run("1m")

	os.Stdout = stdout
	_ = w.Close()
	var got struct{ Units []struct{ Test string } }
	if b := <-out; err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	var tests []string
	for _, u := range got.Units {
		tests = append(tests, u.Test)
	}
	if want := []string{"TestListed", "TestWhole"}; !slices.Equal(tests, want) {
		t.Errorf("units %q, want %q", tests, want)
	}
}

// A package whose test files hold no test has no test file left as code, and
// go test -c then writes no binary: build builds the files as they are.
func TestBuildWritesABinaryWithoutTests(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":         "module example.com/calc\n\ngo 1.24\n",
		"calc.go":        "package calc\n",
		"helper_test.go": "package calc\n\nfunc twice(n int) int { return 2 * n }\n",
	})
	t.Chdir(dir)
	binary := filepath.Join(t.TempDir(), "calc.test")

	if err := build(dir, []string{"helper_test.go"}, binary, "example.com/calc"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(binary); err != nil {
		t.Errorf("build gave no error and no binary: %v", err)
	}
}

// A unit gives its slot back: more units than slots all run. These fail at
// once, since their folder for counters is below a file.
func TestRunAllRunsMoreUnitsThanSlots(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	units := make([]*unit, runtime.NumCPU()+1)
	for i := range units {
		units[i] = &unit{Test: "TestX"}
	}
	done := make(chan error, 1)
	go func() { done <- runAll(units, filepath.Join(file, "u"), "1m", nil) }()

	select {
	case err := <-done:
		if err == nil {
			t.Error("runAll: no error, want one of each unit")
		}
	case <-time.After(10 * time.Second):
		t.Error("a unit still waits for a slot")
	}
}

// A line of the profile without a colon names no block. The go command here
// is a script that writes such a profile.
func TestBlocksSkipsALineWithoutAColon(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf 'mode: set\\n\\nexample.com/a/a.go:1.2,3.4 1 1\\n' > \"${5#-o=}\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	dir := filepath.Join(t.TempDir(), "cov")
	writeFiles(t, dir, map[string]string{"covcounters": ""}) // not empty: blocks reads the profile

	got, err := blocks(&unit{}, dir, map[string]string{"example.com/a": "a"})

	if want := []block{{File: "a/a.go", From: 1, To: 3}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("blocks = %v, %v; want %v", got, err, want)
	}
}

// restore writes a moved test file back with mode 0o644, the mode of the
// file here. It does not keep another mode: go ignores it.
func TestAsCodeDirRestoresTheMode(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"})
	name := filepath.Join(dir, "calc_test.go")
	before, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	restore, err := asCodeDir(dir, []string{"calc_test.go"})
	if err != nil {
		t.Fatal(err)
	}

	if err := restore(); err != nil {
		t.Fatal(err)
	}

	after, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode() != before.Mode() {
		t.Errorf("mode %v, want %v as before", after.Mode(), before.Mode())
	}
}

// writeFiles writes files, by path below dir, with their folders.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
