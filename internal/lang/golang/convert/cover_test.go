package main

import (
	"slices"
	"testing"
)

// The helper answers under the GOFLAGS of todd's coverage map run, -cover
// among other flags (#1634): its own package load drops -cover, under which
// go fails to build a test main, and keeps the other flags: the file of
// the kept -tags converts too.
func TestConversionsUnderCover(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath -cover -tags=extra")
	extra := "//go:build extra\n\npackage shapes\n\nfunc Extra(b Box) string { return describe(b) }\n"
	root := module(t, map[string]string{"go.mod": gomod, "shapes/shapes.go": shapes, "shapes/shapes_test.go": shapesTest, "shapes/extra.go": extra})

	got, err := conversions(root, []line{{"shapes/shapes.go", 4}})

	if want := []line{{"shapes/extra.go", 5}, {"shapes/shapes.go", 20}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
