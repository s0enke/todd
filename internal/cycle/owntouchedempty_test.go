package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// A deleted test is touched even when its body is empty: deleting an empty
// test of the last green is not the cycle's own (#1403).
func TestOwnTouchedDeletesAnEmptyTest(t *testing.T) {
	const (
		a      = "test_a() {\nassert 1\n}\n"
		aWrong = "test_a() {\nassert 1\nassert 9\n}\n"
		empty  = "test_e() {\n}\n"
	)
	if got, ok := OwnTouched(toy.Toy{}, []byte(empty+a), []byte(empty+aWrong), []byte(a)); ok {
		t.Errorf("got %v, want none: test_e is the last green's", got)
	}
}
