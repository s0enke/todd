package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// An edit that deletes a test the last green had is not back, whichever
// function comes first: the functions come from a map, in random order, so
// one call can miss a loop that ends at the untouched test.
func TestBackToLooksPastAnUntouchedTest(t *testing.T) {
	const (
		a = "test_a() {\nassert 1\n}\n"
		b = "test_b() {\nassert 3\n}\n"
	)
	for range 64 {
		if BackTo(toy.Toy{}, []byte(a+b), []byte(a+b), []byte(a)) {
			t.Fatal("BackTo = true, want false: the last green had test_b")
		}
	}
}
