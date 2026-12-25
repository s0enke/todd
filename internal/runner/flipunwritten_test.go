package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// flipperUnderLink is flipper with the command underLink.
type flipperUnderLink struct {
	flipper
	ran string
}

func (f flipperUnderLink) FlipCommand(string, map[string][]string) *lang.Analysis {
	return underLink(f.ran)
}

// A helper that can't be written stops the flip analysis before its command
// starts (#1480).
func TestFlipRunsNothingOnAWriteError(t *testing.T) {
	t.Parallel()
	runsNothing(t, func(root, ran string) error {
		_, err := Flip(git.Adapter{}, flipperUnderLink{ran: ran}, ConfigFrom(nil), root, nil)("pkg", nil)
		return err
	})
}
