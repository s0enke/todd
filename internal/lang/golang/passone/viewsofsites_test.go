package main

import (
	"reflect"
	"strings"
	"testing"
)

// viewsOf leaves a statement site out, as its if/else shows go test's vet
// the mutant already, and puts an expression site inside another's place
// into a view of its own, as one view can put only one of the two in place
// (#1276).
func TestViewsOfSites(t *testing.T) {
	stmt := "package p\n\nfunc f(x int) int {\n\tx++\n\treturn x\n}\n"
	nested := "package p\n\nfunc f(a, b, c int) int {\n\treturn a + b*c\n}\n"
	for _, tc := range []struct {
		name    string
		orig    string
		mutants []mutantOverlay
		want    []view
	}{
		{"statement", stmt, []mutantOverlay{{1, []byte(strings.Replace(stmt, "x++", "x--", 1))}}, nil},
		{"nested", nested, []mutantOverlay{
			{1, []byte(strings.Replace(nested, "a + b*c", "a - b*c", 1))},
			{2, []byte(strings.Replace(nested, "b*c", "b/c", 1))},
		}, []view{
			{strings.Replace(nested, "a + b*c", "a - b*c", 1), map[int][2]int{1: {4, 4}}},
			{strings.Replace(nested, "b*c", "b/c", 1), map[int][2]int{2: {4, 4}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := viewsOf([]byte(tc.orig), tc.mutants, func(int, int) (string, string) { return "int", "" })

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
