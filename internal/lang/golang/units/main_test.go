package main

import (
	"slices"
	"testing"
)

// A unit runs with the environment it inherits plus coverage: flags the
// project sets in GOFLAGS (e.g. -buildvcs=false for builds in TestMain)
// stay (#118).
func TestCoverEnvKeepsInheritedGoflags(t *testing.T) {
	t.Setenv("GOFLAGS", "-buildvcs=false")

	env := coverEnv("/cov")

	if !slices.Contains(env, "GOFLAGS=-buildvcs=false -cover") {
		t.Errorf("GOFLAGS should keep the inherited flags and add -cover: %q", env)
	}
	if !slices.Contains(env, "GOCOVERDIR=/cov") {
		t.Errorf("GOCOVERDIR should be the unit's dir: %q", env)
	}
}
