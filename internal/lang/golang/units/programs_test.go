package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A program that a test starts leaves an open line, as os.StartProcess writes
// it (#2068). One outside the module is in the record by the path that its
// links lead to, so two names of it are one entry: what it reads is in no log.
// A link in the module to it is one of the module's files too. A file that is
// no program, a folder and a name that is gone after the run do not count, and
// a program in the module is one of its files.
func TestReadsOfPrograms(t *testing.T) {
	root := t.TempDir()
	outside, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, root, map[string]string{"tool": "x\n"})
	writeFiles(t, outside, map[string]string{"b": "x\n", "a": "x\n", "c": "x\n", "data": "x\n", "stat": "x\n"})
	if err := errors.Join(os.Chmod(filepath.Join(root, "tool"), 0o755), os.Chmod(filepath.Join(outside, "a"), 0o100),
		os.Chmod(filepath.Join(outside, "b"), 0o755), os.Chmod(filepath.Join(outside, "c"), 0o755),
		os.Chmod(filepath.Join(outside, "data"), 0o644), os.Chmod(filepath.Join(outside, "stat"), 0o755),
		os.Symlink("b", filepath.Join(outside, "also-b")), os.Symlink(filepath.Join(outside, "c"), filepath.Join(root, "linked"))); err != nil {
		t.Fatal(err)
	}
	log := "# test log\nopen tool\nopen linked\n"
	for _, name := range []string{"b", "a", "also-b", "data", "gone", ""} {
		log += "open " + outside + "/" + name + "\n"
	}
	log += "stat " + outside + "/stat\n"

	got := readsOf([]byte(log), root, root)

	want := reads{Files: []string{"linked", "tool"}, Programs: []string{outside + "/a", outside + "/b", outside + "/c"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

// Linux names the binary of the reading process /proc/self/exe (#2068). In a
// log it means the test binary, but the helper that follows it comes to its
// own: neither is a program of the record.
func TestLoggedLeavesOutTheHelper(t *testing.T) {
	root, logs := t.TempDir(), t.TempDir()
	writeFiles(t, logs, map[string]string{"r.1": "open /proc/self/exe\n"})

	got := logged(&unit{logs: true, dir: root, root: root}, logs)

	if got == nil || got.All || len(got.Programs) > 0 {
		t.Errorf("read %+v, want a record without a program", got)
	}
}

// A test may start its own binary again (#2068). That is no program of the
// record: its path is new in each run, and its process has a log of its own.
// Another program beside it counts.
func TestRanLeavesOutItsOwnBinary(t *testing.T) {
	shell, err := filepath.EvalSymlinks("/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	binary := script(t, `echo "open $0" >"$TODD_READS.1"; echo "open /bin/sh" >>"$TODD_READS.1"`)
	linked := filepath.Join(t.TempDir(), "linked") // the temp folder may lie behind a link
	if err := os.Symlink(filepath.Dir(binary), linked); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	u := &unit{Test: "TestA", dir: dir, root: dir, binary: filepath.Join(linked, filepath.Base(binary)), logs: true}

	_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

	if want := (&reads{Programs: []string{shell}}); !reflect.DeepEqual(u.Read, want) {
		t.Errorf("read %+v, want %+v", u.Read, want)
	}
}
