package main

import (
	"reflect"
	"strings"
	"testing"
)

// viewsOf puts one mutant per closure-switched site in place, without the
// closure (#1276): view i holds each site's i-th mutant, so a site with two
// mutants gives two views, and each mutant's arm is the lines its text
// takes in that view.
func TestViewsOf(t *testing.T) {
	orig := "package p\n\nfunc f(a int) bool {\n\treturn a == 1 || a == 2\n}\n"
	mutants := []mutantOverlay{
		{1, []byte(strings.Replace(orig, "a == 1", "a == 2", 1))},
		{2, []byte(strings.Replace(orig, "a == 1", "a == 0", 1))},
		{3, []byte(strings.Replace(orig, "a == 2", "a == 3", 1))},
	}
	typer := func(int, int) (string, string) { return "int", "" }

	got := viewsOf([]byte(orig), mutants, typer)

	want := []view{
		{strings.Replace(orig, "a == 1 || a == 2", "a == 2 || a == 3", 1), map[int][2]int{1: {4, 4}, 3: {4, 4}}},
		{strings.Replace(orig, "a == 1", "a == 0", 1), map[int][2]int{2: {4, 4}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
