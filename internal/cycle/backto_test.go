package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// An edit of a test file is back to the last green when every function it
// touches ends with its last-green shape, or is gone and was not there
// (#1147). A function it leaves alone may differ from the last green.
func TestBackTo(t *testing.T) {
	const (
		a      = "test_a() {\nassert 1\n}\n"
		aMore  = "test_a() {\nassert 1\nassert 2\n}\n"
		b      = "test_b() {\nassert 3\n}\n"
		bMore  = "test_b() {\nassert 3\nassert 4\n}\n"
		marked = "x = 1\n"
	)
	for _, tc := range []struct {
		name     string
		last     []byte
		old, new string
		want     bool
	}{
		{"drops an assertion added this cycle", []byte(a), aMore, a, true},
		{"drops an assertion the last green had", []byte(aMore), aMore, a, false},
		{"deletes a test added this cycle", []byte(a), a + b, a, true},
		{"deletes a test the last green had", []byte(a + b), a + b, a, false},
		{"leaves an untouched test that differs", []byte(a + b), aMore + bMore, a + bMore, true},
		{"deletes a test of a file the last green did not have", nil, b, "", true},
		{"changes the rest away from the last green", []byte(a), aMore, marked + a, false},
		{"puts the rest back", []byte(a), marked + aMore, a, true},
		{"leaves a rest that differs alone", []byte(a), marked + aMore, marked + a, true},
		{"does not parse", nil, b, "test_b() {\n", false},
	} {
		if got := BackTo(toy.Toy{}, tc.last, []byte(tc.old), []byte(tc.new)); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
