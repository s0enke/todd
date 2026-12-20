package lang

import "testing"

// A data set whose parent test fails before it runs has no result of its
// own in the run: it takes the failure of its nearest ancestor with one, or
// of its package's build. A passed ancestor says nothing of it, nor does a
// run with no result for it or its ancestors (#1632).
func TestResultOf(t *testing.T) {
	results := map[UnitID]bool{
		{"p", "TestA"}:     false,
		{"p", "TestB"}:     true,
		{"p", "TestB/one"}: false,
		{"p", "TestC/x"}:   true,
		{"q", ""}:          false,
		{"p", "TestA/own"}: true,
	}
	for _, c := range []struct {
		id         UnitID
		passed, ok bool
	}{
		{UnitID{"p", "TestA"}, false, true},
		{UnitID{"p", "TestA/own"}, true, true},
		{UnitID{"p", "TestA/one"}, false, true},
		{UnitID{"p", "TestA/own/deep"}, false, false},
		{UnitID{"p", "TestA/one/deep"}, false, true},
		{UnitID{"p", "TestB/one/deep"}, false, true},
		{UnitID{"p", "TestB/two"}, false, false},
		{UnitID{"p", "TestC/x/y"}, false, false},
		{UnitID{"p", "TestD/z"}, false, false},
		{UnitID{"q", "TestE/z"}, false, true},
		{UnitID{"q", "TestE"}, false, true},
	} {
		if passed, ok := ResultOf(results, c.id); passed != c.passed || ok != c.ok {
			t.Errorf("ResultOf(%v) = %v, %v; want %v, %v", c.id, passed, ok, c.passed, c.ok)
		}
	}
}
