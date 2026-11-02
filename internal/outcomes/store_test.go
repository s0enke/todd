package outcomes_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// open is outcomes.Open of a new temp dir; it fails the test on nil.
func open(t *testing.T) (*outcomes.Store, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "outcomes")
	s := outcomes.Open(dir)
	if s == nil {
		t.Fatal("Open: nil")
	}
	return s, dir
}

func key(s string) [32]byte {
	return outcomes.Run{Root: s, Command: goTest}.Key()
}

// A test run's result and its per-unit results read back as written.
func TestStoreReadsBack(t *testing.T) {
	s, _ := open(t)
	written := map[string]outcomes.Outcome{
		"green": {Result: lang.Green, Units: map[[2]string]bool{{"example.com/calc", "TestAdd"}: true}},
		"red":   {Result: lang.Red, Units: map[[2]string]bool{{"example.com/calc", "TestAdd"}: false, {"example.com/calc", "TestSub"}: true}},
		"amber": {Result: lang.Amber, Cause: "compile-error", Units: map[[2]string]bool{{"example.com/calc", ""}: false}},
	}
	for name, o := range written {
		s.Put(key(name), o)
	}
	for name, want := range written {
		got, ok := s.Get(key(name))
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v (hit %v), want %+v", name, got, ok, want)
		}
	}
	if _, ok := s.Get(key("never")); ok {
		t.Error("a run never stored: want a miss")
	}
}

// A timeout and a run without a result (it failed to start, hit the
// check's deadline, or its output could not be read) are never stored:
// the next try runs again.
func TestStoreKeepsNoTimeoutOrProblem(t *testing.T) {
	s, _ := open(t)
	for name, o := range map[string]outcomes.Outcome{
		"timeout":   {Result: lang.Amber, Cause: "timeout"},
		"no result": {},
	} {
		s.Put(key(name), o)
		if got, ok := s.Get(key(name)); ok {
			t.Errorf("%s: stored as %+v, want a miss", name, got)
		}
	}
}

// A damaged entry, garbage in the directory or a directory that can't be
// opened is a miss, never an error.
func TestStoreBrokenIsMiss(t *testing.T) {
	s, dir := open(t)
	s.Put(key("damaged"), outcomes.Outcome{Result: lang.Green})
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return os.WriteFile(path, []byte("garbage"), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := s.Get(key("damaged")); ok {
		t.Errorf("damaged entry: got %+v, want a miss", got)
	}

	s, dir = open(t)
	s.Put(key("kept"), outcomes.Outcome{Result: lang.Red})
	write(t, dir, "junk", "garbage")
	write(t, dir, "ab/junk-d", "garbage")
	if got, ok := outcomes.Open(dir).Get(key("kept")); !ok || got.Result != lang.Red {
		t.Errorf("garbage next to an entry: got %+v (hit %v), want red", got, ok)
	}

	file := filepath.Join(t.TempDir(), "file")
	write(t, filepath.Dir(file), "file", "not a directory")
	s = outcomes.Open(filepath.Join(file, "outcomes"))
	s.Put(key("off"), outcomes.Outcome{Result: lang.Green})
	if _, ok := s.Get(key("off")); ok {
		t.Error("a directory that can't be opened: want a miss")
	}
}
