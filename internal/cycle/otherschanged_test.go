package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// OthersChanged: a test file holds, besides the named tests, a test added or
// changed since the last green, or other code changed since then, so broken
// code in a run of the named tests may come from it (#1403). A version
// that does not parse counts as changed.
func TestOthersChanged(t *testing.T) {
	const (
		a      = "test_a() {\nassert 1\n}\n"
		aWrong = "test_a() {\nassert 9\n}\n"
		b      = "test_b() {\nassert 3\n}\n"
		c      = "test_c() {\nassert 5\n}\n"
		helper = "h() {\necho 1\n}\n"
		helped = "h() {\necho 2\n}\n"
	)
	for _, tc := range []struct {
		name    string
		last    []byte
		new     string
		changed bool
	}{
		{"only the named test is new", []byte(a), a + b, false},
		{"a new file of only the named test", nil, b, false},
		{"a test deleted", []byte(a + c), a + b, false},
		{"another test added", []byte(a), a + b + c, true},
		{"another test changed", []byte(a), aWrong + b, true},
		{"a helper changed", []byte(helper + a), helped + a + b, true},
		{"the last green's file does not parse", []byte("test_a() {\n"), a + b, true},
		{"the new file does not parse", []byte(a), a + "test_b() {\n", true},
	} {
		if got := OthersChanged(toy.Toy{}, tc.last, []byte(tc.new), []string{"test_b"}); got != tc.changed {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.changed)
		}
	}
}
