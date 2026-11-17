package judge

import "testing"

// A test edit has no result before it (#755): Reran then holds the rerun's
// results, as it does for a before that ran.
func TestReranWithoutABefore(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Reran panicked: %v", r)
		}
	}()
	after := State{Result: 2, Units: map[[2]string]bool{{"p", "TestOther"}: false}}

	got := Reran(State{}, after, map[[2]string]bool{{"p", "TestOther"}: true})

	if !got.Units[[2]string{"p", "TestOther"}] {
		t.Errorf("units %v, want p TestOther passed", got.Units)
	}
}
