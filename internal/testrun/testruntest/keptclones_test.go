package testruntest

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
)

// The in-memory store shares the kept and the proven maps between the clones
// of its project, and each clone has its latest map (#2081).
func TestKeptMapsSharesBetweenTheClones(t *testing.T) {
	k := &KeptMaps{Project: "p"}
	if err := errors.Join(
		k.Save("/a", mapOf(now, "a")), k.SaveProven("/a", mapOf(now, "a")),
		k.Save("/b", mapOf(far, "b")), k.SaveProven("/b", mapOf(far, "b")),
	); err != nil {
		t.Fatal(err)
	}
	if got, want := answers(k, "/b"), []string{"b", "a", "a", "none", "none", "b", "a"}; !slices.Equal(got, want) {
		t.Errorf("the clone b sees %q, want %q", got, want)
	}
	if got, want := answers(k, "/a"), []string{"a", "a", "a", "none", "none", "b", "a"}; !slices.Equal(got, want) {
		t.Errorf("the clone a sees %q, want %q", got, want)
	}
	if got := nameOf(k.Latest("/c")); got != "none" {
		t.Errorf("the latest map of a new clone is %q, want none", got)
	}
}

// A save of the same tree in another clone leaves the map of the first one
// (#2081).
func TestKeptMapsKeepsTheSameTreeOfEachClone(t *testing.T) {
	k := &KeptMaps{Project: "p"}
	for _, root := range []string{"/a", "/b", "/b"} {
		if err := errors.Join(k.Save(root, mapOf(now, root)), k.SaveProven(root, mapOf(now, root))); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := answers(k, "/a"), []string{"/a", "/b", "/b", "none", "none", "/b", "/a"}; !slices.Equal(got, want) {
		t.Errorf("the clone a sees %q, want %q", got, want)
	}
}

// A map of another clone in another environment is neither the nearest nor
// hides the one of the tree; the own one can be the nearest (#2081).
func TestKeptMapsSkipsAnotherEnvironmentOfAnotherClone(t *testing.T) {
	k := &KeptMaps{Project: "p"}
	if err := errors.Join(k.Save("/a", mapOf(now, "a")), k.SaveProven("/a", mapOf(now, "a"))); err != nil {
		t.Fatal(err)
	}
	if got := nameOf(k.Nearest("/b", moved)); got != "none" || len(k.NearestProven("/b", moved)) != 0 {
		t.Errorf("the clone b sees %q and proven maps %v, want none", got, k.NearestProven("/b", moved))
	}
	if got := nameOf(k.Nearest("/a", moved)); got != "a" || len(k.NearestProven("/a", moved)) != 0 {
		t.Errorf("the clone a sees %q and proven maps %v, want its own and none", got, k.NearestProven("/a", moved))
	}
	if err := k.Save("/b", mapOf(moved, "b")); err != nil {
		t.Fatal(err)
	}
	if got := nameOf(k.Of("/b", now)); got != "a" {
		t.Errorf("the map of the tree is %q beside an own one of another environment, want a", got)
	}
}

// Two maps of the same tree count as two of the three nearest (#2081).
func TestKeptMapsGivesThreeProvenMapsAlsoOfOneTree(t *testing.T) {
	k := &KeptMaps{Project: "p"}
	if err := errors.Join(
		k.SaveProven("/a", mapOf(near, "a near")), k.SaveProven("/a", mapOf(now, "a now")),
		k.SaveProven("/b", mapOf(near, "b near")), k.SaveProven("/b", mapOf(tied, "b tied")),
	); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range k.NearestProven("/a", now) {
		got = append(got, nameOf(c, true))
	}
	if want := []string{"b tied", "b near", "a now"}; !slices.Equal(got, want) {
		t.Errorf("the nearest proven maps are %q, want %q", got, want)
	}
}

// The nearest proven maps are at most three, the one saved last first (#2081).
func TestKeptMapsGivesTheThreeNearestProvenMaps(t *testing.T) {
	k := &KeptMaps{Project: "p"}
	third := covermap.Tree{Files: map[string]string{"a.go": "3", "b.go": "1"}, Environment: "go1"}
	if err := errors.Join(
		k.SaveProven("/a", mapOf(near, "near")), k.SaveProven("/a", mapOf(far, "far")),
		k.SaveProven("/b", mapOf(tied, "tied")), k.SaveProven("/b", mapOf(third, "third")),
	); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range k.NearestProven("/a", now) {
		got = append(got, nameOf(c, true))
		c.TestPackages[0] = "changed after the answer"
	}
	if want := []string{"third", "tied", "near"}; !slices.Equal(got, want) {
		t.Errorf("the nearest proven maps are %q, want %q", got, want)
	}
	if got := nameOf(k.NearestProven("/a", now)[0], true); got != "third" {
		t.Errorf("the first proven map is %q after a change of an answer, want third", got)
	}
}
