package vcstest

import (
	"maps"
	"slices"
	"testing"
)

// Committed writes files, by slash path, into a temp dir and gives it with
// the in-memory adapter of a repository there whose HEAD has them.
func Committed(t testing.TB, files map[string]string) (string, Memory) {
	t.Helper()
	root := t.TempDir()
	if err := write(root, files); err != nil {
		t.Fatalf("vcstest: %v", err)
	}
	m, _ := State{Tracked: slices.Sorted(maps.Keys(files)), Content: files}.Memory(t, root)
	return root, m
}
