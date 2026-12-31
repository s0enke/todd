package main

import (
	"testing"

	"github.com/s0enke/todd/internal/runner"
)

// The core gets the broker with the real chain, over the same store that the
// core gets for the kept maps (#1728).
func TestMapsBrokerIsTheRealChainOverTheKeptMaps(t *testing.T) {
	want := runner.WiredBroker{Kept: keptMaps()}
	if got := mapsBroker(); got != want {
		t.Errorf("the Configurator gives the core %#v, want %#v", got, want)
	}
}
