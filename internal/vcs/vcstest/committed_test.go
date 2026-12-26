package vcstest

import (
	"maps"
	"slices"
	"testing"
)

// Committed gives a dir with the files on disk and the in-memory adapter of
// a repository there that has them committed (#1818).
func TestCommittedWritesTheFilesItsMemoryKnows(t *testing.T) {
	files := map[string]string{"a.go": "a\n", "sub/b.go": "b\n"}
	root, m := Committed(t, files)
	if got := filesIn(root); !maps.Equal(got, files) {
		t.Errorf("on disk: %q, want %q", got, files)
	}
	if got, ok := m.Files(root); !ok || !slices.Equal(got, []string{"a.go", "sub/b.go"}) {
		t.Errorf("Files = %q, %v, want both files, true", got, ok)
	}
	for name, want := range files {
		if got, err := m.File(root, m.Head(root), name); err != nil || string(got) != want {
			t.Errorf("File(HEAD, %q) = %q, %v, want %q", name, got, err, want)
		}
	}
}

// Files that cannot be on disk together fail the test that asked (#1818).
func TestCommittedFailsOnFilesItCannotWrite(t *testing.T) {
	f := &failed{TB: t}
	Committed(f, map[string]string{"a": "file\n", "a/b": "below it\n"})
	if f.msg == "" {
		t.Error("Committed with a file below a file: the test did not fail")
	}
}
