package toy

import (
	"fmt"
	"slices"
	"testing"
)

// A map run's panic record ends its test's unit as failed (#815), with the
// lines it ran; the next test's unit holds only its own.
func TestParseUnitsOfAPanic(t *testing.T) {
	m, err := Toy{}.ParseUnits([]byte("ran calc.toy 2\ntook 10\npanic test_boom\nran calc.toy 5\ntook 5\npass test_add\n"))

	var got []string
	for _, u := range m.Units {
		got = append(got, fmt.Sprintf("%s failed=%v ran=%v", u.Test, u.Failed, u.Ran))
	}
	want := []string{"test_boom failed=true ran=[{calc.toy 2 2}]", "test_add failed=false ran=[{calc.toy 5 5}]"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("units %q (%v), want %q", got, err, want)
	}
}
