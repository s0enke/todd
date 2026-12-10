package result

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A red run that only pre-existing failures make red is green when its
// package's counted units pass again without them; when they do not, the
// package fails outside its tests: red package-failed (#1218).
func TestSettledRun(t *testing.T) {
	units := map[lang.UnitID]bool{{"a", "TestOld"}: false, {"a", "TestNew"}: true}
	counted := map[lang.UnitID]bool{{"a", "TestNew"}: true}
	for _, c := range []struct {
		name  string
		again lang.Result
		want  lang.Result
		cause string
	}{
		{"rerun green", lang.Green, lang.Green, ""},
		{"rerun red", lang.Red, lang.Red, "package-failed"},
		{"rerun amber", lang.Amber, lang.Red, "package-failed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ran []lang.Unit
			r, cause := settledRun(lang.Red, "", units, counted, func(u []lang.Unit) lang.Result {
				ran = u
				return c.again
			})
			if r != c.want || cause != c.cause {
				t.Errorf("got %v %q, want %v %q", r, cause, c.want, c.cause)
			}
			if len(ran) != 1 || ran[0].Package != "a" || ran[0].Test != "TestNew" {
				t.Errorf("reran %v, want a TestNew", ran)
			}
		})
	}
}

// A run Settled leaves red, or one with no counted unit beside the
// pre-existing failure, runs nothing again (#1218).
func TestSettledRunNoRerun(t *testing.T) {
	for _, c := range []struct {
		name           string
		units, counted map[lang.UnitID]bool
		want           lang.Result
	}{
		{"red stays", map[lang.UnitID]bool{{"a", "TestOld"}: false, {"a", "TestNew"}: false}, map[lang.UnitID]bool{{"a", "TestNew"}: false}, lang.Red},
		{"no counted unit", map[lang.UnitID]bool{{"a", "TestOld"}: false}, map[lang.UnitID]bool{}, lang.Green},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _ := settledRun(lang.Red, "", c.units, c.counted, func([]lang.Unit) lang.Result {
				t.Error("reran")
				return lang.Red
			})
			if r != c.want {
				t.Errorf("got %v, want %v", r, c.want)
			}
		})
	}
}
