package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// convertsUnderLink is converts with the command underLink.
type convertsUnderLink struct {
	converts
	ran string
}

func (c convertsUnderLink) ConversionsCommand([]lang.Line) *lang.Analysis { return underLink(c.ran) }

// A helper that can't be written stops the conversion answer before its
// command starts (#1480).
func TestConversionsRunsNothingOnAWriteError(t *testing.T) {
	t.Parallel()
	runsNothing(t, func(root, ran string) error {
		_, err := Conversions(git.Adapter{}, convertsUnderLink{ran: ran}, ConfigFrom(nil), root, nil)(nil)
		return err
	})
}
