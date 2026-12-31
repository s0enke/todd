package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// convertsBy is converts with the command argv.
type convertsBy struct {
	converts
	argv []string
}

func (c convertsBy) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: c.argv}
}

// A command that fails is no answer, whatever it printed (#1481).
func TestConversionsOfAFailedCommand(t *testing.T) {
	t.Parallel()
	l := convertsBy{argv: []string{"sh", "-c", "echo calc.toy; exit 1"}}

	if got, err := Conversions(git.Adapter{}, l, ConfigFrom(nil), t.TempDir(), nil)(nil); err == nil {
		t.Errorf("got %v, want an error", got)
	}
}

// A command that times out is no answer, though the parser takes its empty
// output (#1481).
func TestConversionsOfATimedOutCommand(t *testing.T) {
	t.Parallel()
	c := ConfigFrom(nil)
	c.After = toytest.FireNow // the limit fires at once
	l := convertsBy{argv: []string{"sleep", "60"}}

	if got, err := Conversions(git.Adapter{}, l, c, t.TempDir(), nil)(nil); err == nil {
		t.Errorf("got %v, want an error", got)
	}
}
