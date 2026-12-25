package main

import (
	"slices"
	"testing"
)

// Each asked line counts (#1484): two types in two files get the
// conversions of both.
func TestConversionsOfTwoFiles(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod": gomod,
		"a/a.go": "package a\n\ntype A struct{ N int }\n\nfunc Any(a A) any { return a }\n",
		"b/b.go": "package b\n\ntype B struct{ N int }\n\n\nfunc Any(b B) any { return b }\n",
	})

	got, err := conversions(root, []line{{"a/a.go", 3}, {"b/b.go", 3}})

	if want := []line{{"a/a.go", 5}, {"b/b.go", 6}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
