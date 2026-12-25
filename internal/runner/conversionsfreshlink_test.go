package runner

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// convertsFreshUnder is converts whose fresh path is helper/x.
type convertsFreshUnder struct{ converts }

func (convertsFreshUnder) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Fresh: "helper/x", Argv: []string{"echo", "calc.toy"}}
}

// A fresh path under a link is an UnderLinkError, and what lies behind the
// link stays (#1481, roborev 3946).
func TestConversionsRemovesNothingUnderALink(t *testing.T) {
	t.Parallel()
	root, outside := setDir(t)
	linkAt(t, filepath.Join(root, "helper"), outside)

	_, err := Conversions(git.Adapter{}, convertsFreshUnder{}, ConfigFrom(nil), root, nil)(nil)

	if !errors.Is(err, UnderLinkError{File: "helper/x", Link: "helper"}) {
		t.Errorf("got %v, want helper/x under the link helper", err)
	}
	holds(t, filepath.Join(outside, "x"), "now\n")
}
