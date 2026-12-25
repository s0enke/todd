package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// answersUnderLink is answers with the command underLink.
type answersUnderLink struct {
	answers
	ran string
}

func (a answersUnderLink) StandingCommand([]lang.Line) *lang.Analysis { return underLink(a.ran) }

// A helper that can't be written stops the standing answer before its
// command starts (#1480).
func TestStandingRunsNothingOnAWriteError(t *testing.T) {
	t.Parallel()
	runsNothing(t, func(root, ran string) error {
		_, err := Standing(git.Adapter{}, answersUnderLink{ran: ran}, ConfigFrom(nil), root, nil)(nil)
		return err
	})
}
