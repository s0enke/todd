package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A data set whose parent test fails before it runs has no result of its
// own in the run: it takes the failure of its nearest ancestor with one, or
// of its package's build. A passed ancestor says nothing of it, nor does a
// run with no result for it or its ancestors (#1632).
func TestResultOfUnit(t *testing.T) {
	results := map[lang.UnitID]bool{
		{"p", "TestA"}:     false,
		{"p", "TestB"}:     true,
		{"p", "TestB/one"}: false,
		{"p", "TestC/x"}:   true,
		{"q", ""}:          false,
		{"p", "TestA/own"}: true,
	}
	for _, c := range []struct {
		id         lang.UnitID
		passed, ok bool
	}{
		{lang.UnitID{"p", "TestA"}, false, true},
		{lang.UnitID{"p", "TestA/own"}, true, true},
		{lang.UnitID{"p", "TestA/one"}, false, true},
		{lang.UnitID{"p", "TestA/own/deep"}, false, false},
		{lang.UnitID{"p", "TestA/one/deep"}, false, true},
		{lang.UnitID{"p", "TestB/one/deep"}, false, true},
		{lang.UnitID{"p", "TestB/two"}, false, false},
		{lang.UnitID{"p", "TestC/x/y"}, false, false},
		{lang.UnitID{"p", "TestD/z"}, false, false},
		{lang.UnitID{"q", "TestE/z"}, false, true},
		{lang.UnitID{"q", "TestE"}, false, true},
	} {
		if passed, ok := resultOf(results, c.id); passed != c.passed || ok != c.ok {
			t.Errorf("resultOf(%v) = %v, %v; want %v, %v", c.id, passed, ok, c.passed, c.ok)
		}
	}
}
