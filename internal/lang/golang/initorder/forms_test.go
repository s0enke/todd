package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// The order is the same in each form of the binary that keeps its symbols
// (#2230). A stripped one has no order: see TestNoOrder.
func TestOrderInOtherForms(t *testing.T) {
	cgo := maps.Clone(ord)
	cgo["ord/b/b.go"] = strings.Replace(ord["ord/b/b.go"], "import ", "// static int one(void) { return 1; }\nimport \"C\"\n\nimport ", 1) + "\nvar One = C.one()\n"
	for _, tc := range []struct {
		name, goflags string
		files         map[string]string
	}{
		{"position-independent", "-buildmode=pie", ord},
		{"without DWARF", "-ldflags=-w", ord},
		{"cgo", "", cgo},
		{"cgo, position-independent", "-buildmode=pie", cgo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module(t, tc.files)
			t.Setenv("CGO_ENABLED", "1")
			t.Setenv("GOFLAGS", tc.goflags)

			got, err := order("m/ord/p")

			if want := []string{"m/ord/a", "m/ord/b"}; err != nil || !slices.Equal(own(got), want) {
				t.Errorf("got %q (%v), want %q", got, err, want)
			}
		})
	}
}

// Coverage in GOFLAGS adds no package to the order: the whole list is the same.
func TestOrderIsWithoutCoverage(t *testing.T) {
	module(t, ord)
	t.Setenv("GOFLAGS", "")
	want, err := order("m/ord/p")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOFLAGS", "-cover")

	got, err := order("m/ord/p")

	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q (%v), want %q", got, err, want)
	}
}
