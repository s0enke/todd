package main

import (
	"testing"

	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// The core gets the broker with the real chain, over the same store that the
// core gets for the kept maps (#1728): the store of the project (#2081).
func TestMapsBrokerIsTheRealChainOverTheKeptMaps(t *testing.T) {
	kept := cached.Files{Project: "a project"}
	want := runwire.WiredBroker{Kept: kept}
	if got := mapsBroker(kept); got != want {
		t.Errorf("the Configurator gives the core %#v, want %#v", got, want)
	}
}
