package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// An edit that adds a test beside the one it fixes isn't only the cycle's own
// tests changed: it goes as before (#1403).
func TestOwnTouchedWithAnAddedTest(t *testing.T) {
	const (
		a      = "test_a() {\nassert 1\n}\n"
		b      = "test_b() {\nassert 3\n}\n"
		bWrong = "test_b() {\nassert 4\n}\n"
		c      = "test_c() {\nassert 5\n}\n"
	)
	if got, ok := OwnTouched(toy.Toy{}, []byte(a), []byte(a+bWrong), []byte(a+b+c)); ok || got != nil {
		t.Errorf("got %v, %v; want nil, false", got, ok)
	}
}
