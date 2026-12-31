package main

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun/cached"
)

// The core gets the file store: another store would lose the maps when the
// process of the hook ends (#1727).
func TestKeptMapsIsTheFileStore(t *testing.T) {
	kept := keptMaps()
	if _, ok := kept.(cached.Files); !ok {
		t.Errorf("the Configurator gives the core %T, want the file store", kept)
	}
}
