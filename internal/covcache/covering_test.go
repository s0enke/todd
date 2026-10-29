package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestCovering(t *testing.T) {
	ran := lang.Unit{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}
	failed := lang.Unit{Package: "calc", Test: "TestBoom", Failed: true}
	for _, c := range []struct {
		name string
		m    lang.Mutant
		want []string
	}{
		{"first line of a block", lang.Mutant{File: "calc.go", Line: 3}, []string{"TestAdd", "TestBoom"}},
		{"last line of a block", lang.Mutant{File: "calc.go", Line: 5}, []string{"TestAdd", "TestBoom"}},
		{"line above", lang.Mutant{File: "calc.go", Line: 2}, []string{"TestBoom"}},
		{"line below", lang.Mutant{File: "calc.go", Line: 6}, []string{"TestBoom"}},
		{"other file, same line", lang.Mutant{File: "sub.go", Line: 4}, []string{"TestBoom"}},
		{"same file, other spelling", lang.Mutant{File: "./calc.go", Line: 4}, []string{"TestAdd", "TestBoom"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, u := range Covering([]lang.Unit{ran, failed}, c.m) {
				got = append(got, u.Test)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// A map is green once some unit ran and none failed (#193).
func TestGreen(t *testing.T) {
	passed := lang.Unit{Package: "calc", Test: "TestAdd"}
	failed := lang.Unit{Package: "calc", Test: "TestSub", Failed: true}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  bool
	}{
		{"no unit", nil, false},
		{"one passed", []lang.Unit{passed}, true},
		{"all passed", []lang.Unit{passed, passed}, true},
		{"one failed", []lang.Unit{passed, failed}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Green(lang.CoverageMap{Units: c.units}); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestFirstFailed(t *testing.T) {
	units := []lang.Unit{{Package: "calc", Test: "TestA"}, {Package: "calc", Test: "TestB"}, {Package: "calc", Test: "TestC"}}
	for _, c := range []struct {
		name    string
		results map[[2]string]bool
		want    [2]string
	}{
		{"none ran", nil, [2]string{}},
		{"all passed", map[[2]string]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: true, {"calc", "TestC"}: true}, [2]string{}},
		{"the first of two failed", map[[2]string]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: false, {"calc", "TestC"}: false}, [2]string{"calc", "TestB"}},
		{"a failed unit not among units", map[[2]string]bool{{"other", "TestA"}: false, {"calc", "TestC"}: false}, [2]string{"calc", "TestC"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := FirstFailed(units, c.results); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
