package testruntest

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/savedby"
)

// The nearest maps of the in-memory store say whether the clone that asks
// saved them (#2084).
func TestKeptMapsSaysWhoseTheNearestMapsAre(t *testing.T) {
	k := &KeptMaps{Project: "p"}
	if err := errors.Join(
		k.Save("/a", mapOf(now, "a")), k.SaveProven("/a", mapOf(now, "a")),
		k.Save("/b", mapOf(far, "b")), k.SaveProven("/b", mapOf(far, "b")),
	); err != nil {
		t.Fatal(err)
	}
	own, _ := k.Nearest("/a", now)
	other, _ := k.Nearest("/a", far)
	if own.SavedBy != savedby.Own || other.SavedBy != savedby.Other {
		t.Errorf("the nearest maps are of %v and %v, want its own and the other clone's", own.SavedBy, other.SavedBy)
	}
	proven := k.NearestProven("/a", now) // newest first
	if len(proven) != 2 || proven[0].SavedBy != savedby.Other || proven[1].SavedBy != savedby.Own {
		t.Errorf("proven maps %v, want the other clone's and then its own", proven)
	}
}
