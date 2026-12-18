package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// OwnTouched names the tests an edit of a test file touches and keeps, when
// each test it touches is this cycle's: changed since the last green or not
// there (#1403). Everything else in the file stays as it was.
func TestOwnTouched(t *testing.T) {
	const (
		a      = "test_a() {\nassert 1\n}\n"
		aWrong = "test_a() {\nassert 1\nassert 9\n}\n"
		b      = "test_b() {\nassert 3\n}\n"
		bWrong = "test_b() {\nassert 4\n}\n"
		helper = "h() {\necho 1\n}\n"
		helped = "h() {\necho 2\n}\n"
	)
	for _, tc := range []struct {
		name     string
		last     []byte
		old, new string
		want     []string
	}{
		{"fixes a test added this cycle", []byte(a), a + bWrong, a + b, []string{"test_b"}},
		{"drops a check added this cycle", []byte(a), aWrong, a, []string{"test_a"}},
		{"fixes two tests of a new file", nil, aWrong + bWrong, a + b, []string{"test_a", "test_b"}},
		{"changes a test the last green had", []byte(a + b), a + b, a + bWrong, nil},
		{"one touched test is the last green's", []byte(a + b), aWrong + b, a + bWrong, nil},
		{"adds a test", []byte(a), a, a + b, nil},
		{"deletes the only test it touches", []byte(a), a + bWrong, a, nil},
		{"deletes one and fixes another", []byte(""), aWrong + bWrong, a, []string{"test_a"}},
		{"changes a helper too", []byte(helper + a), helper + aWrong, helped + a, nil},
		{"touches nothing", []byte(a), aWrong, aWrong, nil},
		{"does not parse", nil, aWrong, "test_a() {\n", nil},
	} {
		got, ok := OwnTouched(toy.Toy{}, tc.last, []byte(tc.old), []byte(tc.new))
		if ok != (tc.want != nil) || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v %v, want %v", tc.name, got, ok, tc.want)
		}
	}
}
