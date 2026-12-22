package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// On amber, namedFailed counts broken code only: a compile error or a
// panic, whichever tests are named; any other amber cause does not.
func TestNamedFailedAmber(t *testing.T) {
	for cause, want := range map[string]bool{"compile-error": true, "panic": true, "timeout": false} {
		t.Run(cause, func(t *testing.T) {
			if got := namedFailed([]string{"TestA"}, State{Result: lang.Amber, Cause: cause}); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
