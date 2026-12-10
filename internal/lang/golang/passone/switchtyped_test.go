package main

import (
	"reflect"
	"strings"
	"testing"
)

// switchFileTyped switches a non-boolean expression site with the closure type
// its typer gives for the site's byte range, and falls it back with the typer's
// reason when it gives one (#1105).
func TestSwitchFileTyped(t *testing.T) {
	orig := "package p\n\nfunc f(a, b int) int {\n\treturn a + b\n}\n"
	mut := strings.Replace(orig, "a + b", "a - b", 1)
	start := strings.Index(orig, "a + b")
	for _, tc := range []struct {
		name         string
		typ, reason  string
		wantSrc      string
		wantFallback []fallback
	}{
		{"a type switches the site", "int", "",
			strings.Replace(orig, "a + b", "func() int {\nswitch toddMutant {\ncase 1:\nreturn a - b\n}\nreturn a + b\n}()", 1), nil},
		{"a reason falls the site back", "", "unnameable type", orig, []fallback{{1, "unnameable type"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotStart, gotEnd int
			typer := func(s, e int) (string, string) {
				gotStart, gotEnd = s, e
				return tc.typ, tc.reason
			}

			src, fbs := switchFileTyped([]byte(orig), []mutantOverlay{{1, []byte(mut)}}, typer)

			if src != tc.wantSrc || !reflect.DeepEqual(fbs, tc.wantFallback) {
				t.Errorf("got (%q, %v), want (%q, %v)", src, fbs, tc.wantSrc, tc.wantFallback)
			}
			if gotStart != start || gotEnd != start+len("a + b") {
				t.Errorf("typer got [%d, %d), want [%d, %d)", gotStart, gotEnd, start, start+len("a + b"))
			}
		})
	}
}
