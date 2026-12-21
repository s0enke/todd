package main

import (
	"slices"
	"testing"
)

// The helper answers under the GOFLAGS of todd's coverage map run, -cover
// among other flags (#1634): its own package load drops -cover, under which
// go fails to build a test main, and keeps the other flags.
func TestConversionsUnderCover(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath -cover -mod=mod")
	root := module(t, map[string]string{"go.mod": gomod, "shapes/shapes.go": shapes, "shapes/shapes_test.go": shapesTest})

	got, err := conversions(root, []line{{"shapes/shapes.go", 4}})

	if want := []line{{"shapes/shapes.go", 20}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
