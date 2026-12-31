package runner

import (
	"testing"

	"golang.org/x/sync/singleflight"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Each edit check has its own coverage map questions in flight (#2067): two
// checks in one process never share an answer.
func TestForEditKeepsQuestionsInFlightPerCheck(t *testing.T) {
	one := ForEdit(vcstest.Memory{NoRepo: true}, Config{}, toy.Toy{}, "proj")
	two := ForEdit(vcstest.Memory{NoRepo: true}, one, toy.Toy{}, "proj")

	if one.Flight == nil || two.Flight == nil || one.Flight == two.Flight {
		t.Errorf("flights %p and %p, want two of their own", one.Flight, two.Flight)
	}
}

// The askers of a check share its questions in flight (#2067). A
// confirmation run shares none: it runs alone.
func TestFlightIsTheChecks(t *testing.T) {
	f := &Flight{}
	for _, tc := range []struct {
		name string
		c    Config
		want *singleflight.Group
	}{
		{"in a check", Config{Flight: f}, &f.group},
		{"a confirmation run", Config{Flight: f, Confirm: true}, nil},
		{"outside a check", Config{}, nil},
	} {
		if got := tc.c.FlightGroup(); got != tc.want {
			t.Errorf("%s: got %p, want %p", tc.name, got, tc.want)
		}
	}
}
