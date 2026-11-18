package main

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// languageAt picks toy for a toy project by its toy.mod (#770); the
// nearest manifest wins, so a toy project inside a Go module is toy.
func TestLanguageAtToy(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "go.mod"), dispatchMod)
	fixture.WriteFile(t, filepath.Join(dir, "play", "toy.mod"), "")

	l, root := languageAt(filepath.Join(dir, "play"))

	if _, ok := l.(toy.Toy); !ok || root != filepath.Join(dir, "play") {
		t.Errorf("languageAt(play) = %v, %s; want toy at %s", l, root, filepath.Join(dir, "play"))
	}
}
