package toy

import (
	"maps"
	"testing"
)

// A unit of the coverage map's run says why it broke if no check of its test
// failed: a panic. A failed check and a pass have no such cause (#2096).
func TestParseUnitsTellsAPanicFromAFailedCheck(t *testing.T) {
	m, err := Toy{}.ParseUnits([]byte("panic test_boom\nfail test_sub\npass test_add\n"))

	got := map[string]string{}
	for _, u := range m.Units {
		got[u.Test] = u.Broke
	}
	if want := map[string]string{"test_boom": "panic", "test_sub": "", "test_add": ""}; err != nil || !maps.Equal(got, want) {
		t.Errorf("broke %q (%v), want %q", got, err, want)
	}
}
