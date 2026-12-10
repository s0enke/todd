package base

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A package whose failure counts toward no result is run again with its
// counted units only: a package that also fails outside its tests gives the
// same events (#1218). A package with no failure left out runs nothing again.
func TestRerun(t *testing.T) {
	units := map[lang.UnitID]bool{
		{"a", "TestOld"}: false, {"a", "TestB"}: true, {"a", "TestA"}: true,
		{"b", "TestNew"}: false, {"c", "TestC"}: true,
	}
	counted := map[lang.UnitID]bool{
		{"a", "TestB"}: true, {"a", "TestA"}: true,
		{"b", "TestNew"}: false, {"c", "TestC"}: true,
	}

	got := Rerun(units, counted)

	slices.SortFunc(got, func(a, b lang.Unit) int { return strings.Compare(a.Package+" "+a.Test, b.Package+" "+b.Test) })
	want := []lang.Unit{{Package: "a", Test: "TestA"}, {Package: "a", Test: "TestB"}}
	if !slices.EqualFunc(got, want, func(g, w lang.Unit) bool { return g.Package == w.Package && g.Test == w.Test }) {
		t.Errorf("Rerun = %v, want %v", got, want)
	}
}
