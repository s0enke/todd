package main

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
)

// TestBracketStore pins the Configurator's store: the Git adapter's, for the
// work tree at root, with its own data in dir (#1667).
func TestBracketStore(t *testing.T) {
	got := bracketStore("/root", "/dir")
	if want := (git.Store{Root: "/root", Dir: "/dir"}); got != want {
		t.Errorf("bracketStore = %#v, want %#v", got, want)
	}
}
